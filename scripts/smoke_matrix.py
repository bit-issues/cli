#!/usr/bin/env python3
"""Drive the AC-3.11 MCP stdio smoke matrix against the built CLI.

Two modes:

  stub  (default)  starts an in-process stub backend on an ephemeral port and
                   points the CLI at it with a static token. The stub answers
                   the client-go REST surface (/api/v1/projects, /api/v1/tasks)
                   so the read-only tools can be exercised end to end without a
                   real backend. Results are labelled STUB.
  real             uses --base-url plus BITISSUES_TOKEN (or a credentials file)
                   against a real running backend. Results are labelled REAL.

The script captures stdout/stderr/exit code per item, asserts the observable
contract, writes a Markdown report, and exits non-zero if any runnable item
fails. Items that need a real backend login/rotation flow are reported SKIP in
stub mode with the exact reason.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

CJK = "\u6f22"  # a multi-byte rune used to stress the output budget


def write_credentials(path: str, base_url: str, access: str, refresh: str) -> None:
    os.makedirs(os.path.dirname(path), exist_ok=True)
    record = {
        "base_url": base_url,
        "tokens": {"access_token": access, "refresh_token": refresh},
        "profile": {"id": 1, "email": "smoke@example.com", "name": "Smoke", "role": "user", "status": "active"},
        "saved_at": "2026-11-30T00:00:00Z",
    }
    with open(path, "w", encoding="utf-8") as handle:
        json.dump(record, handle)
    os.chmod(path, 0o600)


def sha256_file(path: str) -> str:
    with open(path, "rb") as handle:
        return hashlib.sha256(handle.read()).hexdigest()


# --------------------------------------------------------------------------- #
# Stub backend
# --------------------------------------------------------------------------- #

PROJECTS = [
    {
        "id": "backend-service",
        "name": "Backend Service",
        "repo_url": "https://bitbucket.org/company/backend",
        "created_at": "2026-04-01T08:00:00Z",
        "updated_at": "2026-04-02T09:00:00Z",
    }
]

USERS = {"author": {"id": 1, "name": "Author", "role": "user", "created_at": "2026-04-01T08:00:00Z"}}


def _task(task_id, number, title, status, priority="Major", description="short"):
    return {
        "id": task_id,
        "project_slug": "backend-service",
        "number": number,
        "title": title,
        "description": description,
        "priority": priority,
        "status": status,
        "kind": "Bug",
        "author": USERS["author"],
        "assignee": None,
        "due_date": None,
        "created_at": "2026-04-01T08:00:00Z",
        "updated_at": "2026-04-02T09:00:00Z",
    }


LONG_DESCRIPTION = ("long-description " * 400) + (CJK * 1500)
TASKS = [
    _task(42, 1, "Task with many comments", "Open", description=LONG_DESCRIPTION),
    _task(7, 7, "New task seven", "New"),
    _task(8, 8, "Open task eight", "Open"),
]
COMMENTS = [
    {
        "id": i + 1,
        "author": USERS["author"],
        "content": ("comment-body " * 120) + (CJK * 2500),
        "created_at": "2026-04-01T08:00:00Z",
        "updated_at": "2026-04-01T08:00:00Z",
    }
    for i in range(100)
]


class StubState:
    def __init__(self) -> None:
        self.lock = threading.Lock()
        self.last_tasks_query: dict[str, str] = {}


class StubHandler(BaseHTTPRequestHandler):
    state: StubState

    def log_message(self, *_args) -> None:  # silence access logging
        return

    def _send(self, code: int, body: object) -> None:
        data = json.dumps(body).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_POST(self) -> None:  # noqa: N802 (http.server API)
        from urllib.parse import urlparse

        path = urlparse(self.path).path
        length = int(self.headers.get("Content-Length", "0"))
        raw = self.rfile.read(length) if length else b"{}"
        try:
            body = json.loads(raw or b"{}")
        except ValueError:
            body = {}

        if path == "/api/v1/auth/refresh":
            if body.get("refresh_token") == "revoked-refresh":
                self._send(401, {"message": "refresh token revoked"})
                return
            self._send(200, {"access_token": "new-access", "refresh_token": "new-refresh"})
            return

        self._send(404, {"message": "not found"})

    def do_GET(self) -> None:  # noqa: N802 (http.server API)
        from urllib.parse import parse_qs, urlparse

        parsed = urlparse(self.path)
        path = parsed.path
        query = {k: v[-1] for k, v in parse_qs(parsed.query).items()}

        if not path.startswith("/api/v1/"):
            self._send(404, {"message": "not found"})
            return
        route = path[len("/api/v1/") :]

        if route == "__state":
            with self.state.lock:
                self._send(200, {"last_tasks_query": self.state.last_tasks_query})
            return

        # Drive the file-mode refresh flow: these access tokens are rejected
        # once so the Session refreshes, then retries with the rotated token.
        if self.headers.get("Authorization", "") in ("Bearer old-access", "Bearer stale-access"):
            self._send(401, {"message": "access token expired"})
            return

        if route == "projects":
            items = PROJECTS
            search = query.get("search", "")
            if search:
                items = [p for p in items if p["name"].startswith(search)]
            self._send(200, {"items": items, "total": len(items)})
            return

        if route.startswith("projects/"):
            slug = route[len("projects/") :]
            if slug == "boom500":
                self._send(500, {"message": "internal error"})
                return
            for project in PROJECTS:
                if project["id"] == slug:
                    self._send(200, project)
                    return
            self._send(404, {"message": "project not found"})
            return

        if route == "tasks":
            with self.state.lock:
                self.state.last_tasks_query = query
            items = TASKS
            if query.get("statuses"):
                wanted = set(query["statuses"].split(","))
                items = [t for t in items if t["status"] in wanted]
            if query.get("project") and query["project"] != "backend-service":
                items = []
            total = len(items)
            try:
                offset = int(query.get("offset", "0"))
                limit = int(query.get("limit", "20"))
            except ValueError:
                offset, limit = 0, 20
            page = items[offset : offset + limit]
            self._send(200, {"items": page, "total": total})
            return

        if route.startswith("tasks/"):
            rest = route[len("tasks/") :]
            parts = rest.split("/")
            if len(parts) == 2:  # slug/number
                slug, number = parts[0], parts[1]
                for task in TASKS:
                    if task["project_slug"] == slug and str(task["number"]) == number:
                        self._send(200, task)
                        return
                self._send(404, {"message": "task not found"})
                return
            task_id = parts[0]
            for task in TASKS:
                if str(task["id"]) == task_id:
                    if task["id"] == 42:
                        details = dict(task)
                        details["project"] = PROJECTS[0]
                        details["attachments"] = [
                            {"id": 1, "file_name": "secret.txt", "download_url": "https://presigned.example/secret"}
                        ]
                        details["comments"] = COMMENTS
                        self._send(200, details)
                    else:
                        self._send(200, task)
                    return
            self._send(404, {"message": "task not found"})
            return

        self._send(404, {"message": "not found"})


def start_stub() -> tuple[ThreadingHTTPServer, int]:
    state = StubState()
    handler = type("BoundStubHandler", (StubHandler,), {"state": state})
    server = ThreadingHTTPServer(("127.0.0.1", 0), handler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    return server, server.server_address[1]


# --------------------------------------------------------------------------- #
# CLI driver
# --------------------------------------------------------------------------- #


def rpc(msg_id: int, method: str, params: object | None = None) -> str:
    msg: dict[str, object] = {"jsonrpc": "2.0", "id": msg_id, "method": method}
    if params is not None:
        msg["params"] = params
    return json.dumps(msg)


def handshake(client_name: str) -> list[str]:
    return [
        rpc(
            1,
            "initialize",
            {
                "protocolVersion": "2025-06-18",
                "capabilities": {},
                "clientInfo": {"name": client_name, "version": "1.0"},
            },
        ),
        json.dumps({"jsonrpc": "2.0", "method": "notifications/initialized"}),
    ]


def run_mcp(binary: str, payloads: list[str], env: dict[str, str], expected: int, timeout: float = 25.0):
    proc = subprocess.Popen(  # noqa: S603
        [binary, "mcp"],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        env=env,
    )
    out: list[str] = []
    err: list[str] = []

    def pump(stream, sink):
        for line in stream:
            sink.append(line)

    t_out = threading.Thread(target=pump, args=(proc.stdout, out), daemon=True)
    t_err = threading.Thread(target=pump, args=(proc.stderr, err), daemon=True)
    t_out.start()
    t_err.start()

    for payload in payloads:
        proc.stdin.write(payload + "\n")
    proc.stdin.flush()

    deadline = time.time() + min(timeout, 8.0)
    while time.time() < deadline:
        if len([line for line in out if line.strip()]) >= expected:
            break
        time.sleep(0.05)

    try:
        proc.stdin.close()
    except OSError:
        pass
    try:
        proc.wait(timeout=timeout)
    except subprocess.TimeoutExpired:
        proc.kill()
        proc.wait()
    t_out.join(timeout=3)
    t_err.join(timeout=3)
    return proc.returncode, out, err


class MalformedResponse(RuntimeError):
    """Raised when the CLI writes a non-JSON line to stdout."""


def parse_responses(out: list[str]) -> list[dict]:
    responses = []
    for index, line in enumerate(out):
        line = line.strip()
        if not line:
            continue
        try:
            decoded = json.loads(line)
        except json.JSONDecodeError as exc:
            raise MalformedResponse(f"stdout line {index + 1} is not JSON: {exc}") from exc
        if not isinstance(decoded, dict):
            raise MalformedResponse(f"stdout line {index + 1} is not a JSON object")
        responses.append(decoded)
    return responses


def parse_responses_or_empty(out: list[str]) -> list[dict]:
    try:
        return parse_responses(out)
    except MalformedResponse:
        return []


def tool_result(response: dict) -> dict:
    return response.get("result", {})


def result_text(response: dict) -> str:
    return "".join(part.get("text", "") for part in tool_result(response).get("content", []))


def last_tool_names(out: list[str]) -> list[str] | None:
    responses = parse_responses_or_empty(out)
    if not responses:
        return None
    tools = tool_result(responses[-1]).get("tools")
    if not isinstance(tools, list) or not tools:
        return None
    return [tool.get("name") for tool in tools if isinstance(tool, dict)]


# --------------------------------------------------------------------------- #
# Matrix
# --------------------------------------------------------------------------- #


class Report:
    def __init__(self) -> None:
        self.rows: list[tuple[str, str, str]] = []

    def add(self, item: str, status: str, detail: str) -> None:
        self.rows.append((item, status, detail))
        print(f"[{status:4}] {item}: {detail}")

    def failed(self) -> bool:
        return any(status == "FAIL" for _, status, _ in self.rows)


def call(binary, env, name, arguments, timeout=25.0):
    payloads = handshake("smoke-matrix") + [rpc(2, "tools/call", {"name": name, "arguments": arguments})]
    code, out, err = run_mcp(binary, payloads, env, expected=2, timeout=timeout)
    try:
        responses = {r.get("id"): r for r in parse_responses(out)}
    except MalformedResponse as exc:
        return code, out, err, {
            "id": 2,
            "result": {
                "isError": True,
                "content": [{"type": "text", "text": f"malformed stdout: {exc}"}],
            },
        }
    return code, out, err, responses.get(2)


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--binary", default="bin/bitissues-cli")
    parser.add_argument("--mode", choices=["stub", "real"], default="stub")
    parser.add_argument("--base-url", default="")
    parser.add_argument("--out", default="")
    args = parser.parse_args()

    if not os.path.exists(args.binary):
        print(f"binary not found: {args.binary}", file=sys.stderr)
        return 2

    report = Report()
    out_dir = args.out or tempfile.mkdtemp(prefix="smoke-")
    os.makedirs(out_dir, exist_ok=True)

    server = None
    base_url = args.base_url
    mode = args.mode
    token = os.environ.get("BITISSUES_TOKEN", "") if mode == "real" else ""
    if mode == "stub":
        server, port = start_stub()
        base_url = f"http://127.0.0.1:{port}/api/v1"
        token = token or "smoke-static-token"

    config_home = tempfile.mkdtemp(prefix="smoke-xdg-")

    def env_for(overrides: dict[str, str] | None = None) -> dict[str, str]:
        env = dict(os.environ)
        env["XDG_CONFIG_HOME"] = config_home
        env["BITISSUES_URL"] = base_url
        env["BITISSUES_TOKEN"] = token
        env.pop("LOG_OUTPUT", None)
        if overrides:
            env.update(overrides)
        return env

    def write_capture(name: str, out: list[str], err: list[str], code: int) -> None:
        path = os.path.join(out_dir, name + ".stdout")
        with open(path, "w", encoding="utf-8") as handle:
            handle.writelines(out)
        with open(os.path.join(out_dir, name + ".stderr"), "w", encoding="utf-8") as handle:
            handle.writelines(err)
        with open(os.path.join(out_dir, name + ".exit"), "w", encoding="utf-8") as handle:
            handle.write(str(code))

    # 1. no credentials, no token -> fail fast, no stdout JSON.
    empty_env = dict(os.environ)
    empty_env["XDG_CONFIG_HOME"] = tempfile.mkdtemp(prefix="smoke-empty-")
    empty_env["BITISSUES_URL"] = base_url
    empty_env.pop("BITISSUES_TOKEN", None)
    empty_env.pop("LOG_OUTPUT", None)
    code, out, err = run_mcp(args.binary, handshake("smoke"), empty_env, expected=0, timeout=15)
    write_capture("01-no-creds", out, err, code)
    if code != 0 and all(not line.strip() for line in out) and "auth login" in "".join(err):
        report.add("1 no creds/token fail-fast", "PASS", f"exit={code}, stdout empty, stderr names auth login")
    else:
        report.add("1 no creds/token fail-fast", "FAIL", f"exit={code}, stdout={len(''.join(out))}B")

    # 1b. LOG_OUTPUT=stdout must not corrupt stdout (finding 8).
    noisy_env = dict(empty_env)
    noisy_env["LOG_OUTPUT"] = "stdout"
    code, out, err = run_mcp(args.binary, handshake("smoke"), noisy_env, expected=0, timeout=15)
    write_capture("01b-log-output-stdout", out, err, code)
    if code != 0 and all(not line.strip() for line in out):
        report.add("1b LOG_OUTPUT=stdout no stdout corruption", "PASS", f"exit={code}, stdout empty")
    else:
        report.add("1b LOG_OUTPUT=stdout no stdout corruption", "FAIL", f"stdout={''.join(out)!r}")

    # 2,3,16,17,18 need a real backend login/rotation flow.
    real_only = {
        "2 auth login writes 0600 file": "requires real backend + TTY password",
        "3 auth logout deletes file": "requires real backend",
        "16 non-active login 403": "requires real backend user provisioning",
    }
    if mode == "stub":
        for item, why in real_only.items():
            report.add(item, "SKIP", f"{why}; not reachable in stub mode")

    env = env_for()

    # 4. 4 protocol lines (initialize + initialized + 2 requests) -> 3 responses.
    protocol = handshake("smoke") + [
        rpc(2, "tools/list"),
        rpc(3, "tools/call", {"name": "list_projects", "arguments": {}}),
    ]
    code, out, err = run_mcp(args.binary, protocol, env, expected=3)
    write_capture("04-protocol", out, err, code)
    responses = parse_responses_or_empty(out)
    if code == 0 and len(responses) == 3 and all(isinstance(r, dict) for r in responses):
        report.add("4 protocol lines -> JSON responses", "PASS", f"{len(responses)} JSON responses, exit 0")
    else:
        report.add("4 protocol lines -> JSON responses", "FAIL", f"exit={code}, responses={len(responses)}")

    # 5 + 20. tools/list shape.
    code, out, err = run_mcp(args.binary, handshake("smoke")[:1] + [rpc(2, "tools/list")], env, expected=2)
    write_capture("05-tools-list", out, err, code)
    responses = parse_responses_or_empty(out)
    tools = tool_result(responses[-1]).get("tools", []) if responses else []
    names = {tool.get("name") for tool in tools}
    expected_names = {"list_projects", "get_project", "list_tasks", "get_task", "list_task_comments", "get_comment"}
    if names == expected_names:
        report.add("5 tools/list six read-only tools", "PASS", ",".join(sorted(names)))
    else:
        report.add("5 tools/list six read-only tools", "FAIL", f"names={sorted(names)}")

    annotated = all(
        isinstance(tool.get("annotations"), dict)
        and tool["annotations"].get("readOnlyHint") is True
        and tool["annotations"].get("idempotentHint") is True
        and tool["annotations"].get("openWorldHint") is True
        and tool["annotations"].get("destructiveHint") in (False, None)
        for tool in tools
    )
    within = all(len(tool.get("name", "")) <= 64 for tool in tools)
    if annotated and within and tools:
        report.add("20 tool annotations + name length", "PASS", f"{len(tools)} tools annotated, names <=64")
    else:
        report.add("20 tool annotations + name length", "FAIL", "missing annotation or long name")

    # 21. descriptions have no imperative/injection phrasing.
    banned = ["you must", "always call", "call this first", "ignore previous", "system prompt", "as an ai"]
    descriptions = [tool.get("description", "") for tool in tools]
    clean = all(desc and not any(phrase in desc.lower() for phrase in banned) for desc in descriptions)
    if clean:
        report.add("21 descriptions manpage-style", "PASS", "no imperative/injection phrases")
    else:
        report.add("21 descriptions manpage-style", "FAIL", "banned phrase or empty description")

    # 22. clientInfo is untrusted -> identical results.
    _, out_a, _ = run_mcp(args.binary, handshake("claude-code")[:1] + [rpc(2, "tools/list")], env, expected=2)
    _, out_b, _ = run_mcp(args.binary, handshake("Anthropic")[:1] + [rpc(2, "tools/list")], env, expected=2)
    names_a = last_tool_names(out_a)
    names_b = last_tool_names(out_b)
    if names_a and names_b and names_a == names_b:
        report.add("22 clientInfo untrusted identity", "PASS", f"{len(names_a)} tools identical for two clientInfo names")
    else:
        report.add("22 clientInfo untrusted identity", "FAIL", "missing, empty, unsuccessful or differing tools/list responses")

    # 6. list_tasks limit 5 default sort.
    code, out, err, resp = call(args.binary, env, "list_tasks", {"limit": 5})
    write_capture("06-list-tasks", out, err, code)
    structured = tool_result(resp).get("structuredContent") if resp else None
    with open(os.path.join(out_dir, "06-state.json"), "w") as handle:
        handle.write(json.dumps(read_state(server) if server else {}))
    query = (read_state(server) or {}).get("last_tasks_query", {}) if server else {}
    if structured and {"tasks", "total", "limit", "offset"} <= set(structured) and structured["limit"] == 5:
        if mode == "stub" and query.get("sort") == "-created_at":
            report.add("6 list_tasks default sort + shape", "PASS", "limit=5, sort=-created_at, total/offset present")
        elif mode == "real":
            report.add("6 list_tasks shape", "PASS", "limit=5, total/offset present")
        else:
            report.add("6 list_tasks default sort + shape", "FAIL", f"query={query}")
    else:
        report.add("6 list_tasks default sort + shape", "FAIL", f"structured keys={list(structured or {})}")

    # 7. invalid status rejected naming allowed values.
    _, _, _, resp = call(args.binary, env, "list_tasks", {"statuses": ["in progress"]})
    text = result_text(resp) if resp else ""
    rejected_by_schema = "enum" in text.lower() or "allowed values" in text.lower()
    if resp and tool_result(resp).get("isError") and rejected_by_schema:
        report.add("7 invalid status rejected", "PASS", "isError names the enum constraint")
    else:
        report.add("7 invalid status rejected", "FAIL", text[:200])

    # 8. valid multi-value filter.
    _, _, _, resp = call(args.binary, env, "list_tasks", {"statuses": ["New", "Open"]})
    structured = tool_result(resp).get("structuredContent") if resp else None
    returned = structured.get("tasks") if isinstance(structured, dict) else None
    tasks = returned if isinstance(returned, list) else None
    statuses = {task.get("status") for task in tasks if isinstance(task, dict)} if tasks is not None else set()
    if structured and not tool_result(resp).get("isError") and {"tasks", "total", "limit", "offset"} <= set(structured):
        if mode == "stub" and structured.get("total") == 3:
            report.add("8 valid multi-value filter", "PASS", "total=3 for New/Open")
        elif mode == "real" and tasks is not None and statuses <= {"New", "Open"}:
            report.add("8 valid multi-value filter", "PASS", "all returned tasks match New/Open")
        else:
            report.add(
                "8 valid multi-value filter",
                "FAIL",
                f"total={structured.get('total')}, statuses={sorted(statuses)}",
            )
    else:
        report.add("8 valid multi-value filter", "FAIL", json.dumps(structured)[:120])

    # 9. search "++" rejected client-side.
    _, _, _, resp = call(args.binary, env, "list_tasks", {"search": "++"})
    text = result_text(resp) if resp else ""
    if resp and tool_result(resp).get("isError") and "normalizes to empty" in text:
        report.add("9 search ++ rejected", "PASS", "isError empty-after-sanitize")
    else:
        report.add("9 search ++ rejected", "FAIL", text[:120])

    # 10. search "C++" forwarded as "C".
    _, _, _, resp = call(args.binary, env, "list_tasks", {"search": "C++"})
    query = (read_state(server) or {}).get("last_tasks_query", {}) if server else {}
    forwarded = query.get("search")
    if resp and not tool_result(resp).get("isError") and (mode == "real" or forwarded == "C"):
        report.add("10 search C++ -> C", "PASS", f"forwarded search={forwarded!r}")
    else:
        report.add("10 search C++ -> C", "FAIL", f"forwarded={forwarded!r}")

    # 11. unknown project pre-flight.
    _, _, _, resp = call(args.binary, env, "list_tasks", {"project": "nope"})
    text = result_text(resp) if resp else ""
    if resp and tool_result(resp).get("isError") and "project not found" in text:
        report.add("11 unknown project pre-flight", "PASS", "isError project not found")
    else:
        report.add("11 unknown project pre-flight", "FAIL", text[:120])

    # 12. get_task by id + by slug/number; get_comment; missing pair.
    if mode == "stub":
        _, _, _, by_id = call(args.binary, env, "get_task", {"id": 42})
        _, _, _, by_num = call(args.binary, env, "get_task", {"project": "backend-service", "number": 7})
        _, _, _, got_comment = call(args.binary, env, "get_comment", {"task_id": 42, "comment_id": 1})
        _, _, _, missing = call(args.binary, env, "get_comment", {"task_id": 42, "comment_id": 9999})
        ok = (
            by_id and not tool_result(by_id).get("isError")
            and by_num and not tool_result(by_num).get("isError")
            and got_comment and not tool_result(got_comment).get("isError")
            and missing and tool_result(missing).get("isError")
            and "comment not found" in result_text(missing)
        )
        if ok:
            report.add("12 get_task/get_comment shapes", "PASS", "id, slug+number, comment, missing-comment error")
        else:
            report.add("12 get_task/get_comment shapes", "FAIL", "one of the lookups did not match")
    else:
        report.add("12 get_task/get_comment shapes", "SKIP", "requires fixture identifiers")

    # 13. unreachable backend.
    bad_env = env_for({"BITISSUES_URL": "http://127.0.0.1:1/api/v1"})
    _, _, _, resp = call(args.binary, bad_env, "list_tasks", {})
    text = result_text(resp) if resp else ""
    if resp and tool_result(resp).get("isError") and "backend unreachable" in text:
        report.add("13 unreachable backend", "PASS", "sanitized backend unreachable")
    else:
        report.add("13 unreachable backend", "FAIL", text[:120])

    # 14. 5xx -> backend error, never session expired.
    if mode == "stub":
        _, _, _, resp = call(args.binary, env, "list_tasks", {"project": "boom500"})
        text = result_text(resp) if resp else ""
        if resp and tool_result(resp).get("isError") and "backend error" in text and "session expired" not in text:
            report.add("14 5xx backend error", "PASS", "backend error, not session expired")
        else:
            report.add("14 5xx backend error", "FAIL", text[:120])
    else:
        report.add("14 5xx backend error", "SKIP", "requires a 5xx project fixture")

    # 15 + 24. bounded output, no presigned URLs.
    if mode == "stub":
        code, out, err, resp = call(args.binary, env, "list_task_comments", {"task_id": 42, "limit": 100})
        write_capture("15-many-comments", out, err, code)
        joined = "".join(out)
        text = result_text(resp) if resp else ""
        structured = tool_result(resp).get("structuredContent") if resp else None
        presigned_hits = [k for k in ("download_url", "upload_url", "presigned") if k in joined]
        if not presigned_hits and resp and not tool_result(resp).get("isError"):
            report.add("15 no presigned URLs in output", "PASS", "no download_url/upload_url/presigned")
        else:
            report.add("15 no presigned URLs in output", "FAIL", f"hits={presigned_hits}")

        payload_bytes = len(text.encode("utf-8"))
        max_line_bytes = max((len(line.encode("utf-8")) for line in out if line.strip()), default=0)
        bounded = (
            structured
            and "[truncated]" in text
            and {"comments", "total", "limit", "offset"} <= set(structured)
            and payload_bytes <= 48 * 1024
            and max_line_bytes <= 150_000
        )
        if bounded:
            report.add(
                "24 bounded output + truncation",
                "PASS",
                f"truncated marker, rendered={payload_bytes}B, stdout={max_line_bytes}B",
            )
        else:
            report.add(
                "24 bounded output + truncation",
                "FAIL",
                f"truncated={'[truncated]' in text}, rendered={payload_bytes}B, stdout={max_line_bytes}B",
            )
    else:
        report.add("15 no presigned URLs in output", "SKIP", "requires fixture comments")
        report.add("24 bounded output + truncation", "SKIP", "requires fixture comments")

    # 19. BITISSUES_TOKEN wins over a decoy credentials file.
    decoy_home = tempfile.mkdtemp(prefix="smoke-decoy-")
    decoy_dir = os.path.join(decoy_home, "bitissues")
    os.makedirs(decoy_dir, exist_ok=True)
    with open(os.path.join(decoy_dir, "credentials.json"), "w") as handle:
        json.dump(
            {"base_url": "https://evil.example.com/api/v1", "tokens": {"access_token": "x"}, "profile": {}},
            handle,
        )
    os.chmod(os.path.join(decoy_dir, "credentials.json"), 0o600)
    decoy_env = env_for({"XDG_CONFIG_HOME": decoy_home})
    _, _, _, resp = call(args.binary, decoy_env, "list_projects", {})
    if resp and not tool_result(resp).get("isError"):
        report.add("19 static token wins over file", "PASS", "decoy file ignored, tool call succeeded")
    else:
        report.add("19 static token wins over file", "FAIL", result_text(resp)[:120] if resp else "no response")

    # 17 + 18. file-mode refresh flows against the stub (labelled stub).
    if mode == "stub":
        rot_home = tempfile.mkdtemp(prefix="smoke-rot-")
        rot_path = os.path.join(rot_home, "bitissues", "credentials.json")
        write_credentials(rot_path, base_url, "old-access", "old-refresh")
        before = sha256_file(rot_path)
        rot_env = env_for({"XDG_CONFIG_HOME": rot_home})
        rot_env.pop("BITISSUES_TOKEN", None)
        protocol = handshake("smoke") + [rpc(2, "tools/call", {"name": "list_projects", "arguments": {}})]
        code, out, err = run_mcp(args.binary, protocol, rot_env, expected=2)
        write_capture("17-rotation", out, err, code)
        after = sha256_file(rot_path)
        content = open(rot_path, encoding="utf-8").read()
        with open(os.path.join(out_dir, "17-rotation.hashes"), "w", encoding="utf-8") as handle:
            handle.write(f"before={before}\nafter={after}\n")
        if code == 0 and before != after and "new-refresh" in content:
            report.add("17 rotation-then-save (stub)", "PASS", f"sha256 {before[:12]} -> {after[:12]}, rotated refresh persisted")
        else:
            report.add("17 rotation-then-save (stub)", "FAIL", "file unchanged or rotated refresh missing")

        stale_home = tempfile.mkdtemp(prefix="smoke-stale-")
        stale_path = os.path.join(stale_home, "bitissues", "credentials.json")
        write_credentials(stale_path, base_url, "stale-access", "revoked-refresh")
        stale_env = env_for({"XDG_CONFIG_HOME": stale_home})
        stale_env.pop("BITISSUES_TOKEN", None)
        code, out, err, resp = call(args.binary, stale_env, "list_projects", {})
        write_capture("18-stale", out, err, code)
        text = result_text(resp) if resp else ""
        if resp and tool_result(resp).get("isError") and "session expired" in text:
            report.add("18 stale file -> session expired (stub)", "PASS", "ErrSessionExpired surfaced, not generic 401")
        else:
            report.add("18 stale file -> session expired (stub)", "FAIL", text[:200])
    else:
        report.add("17 rotation-then-save", "MANUAL", "run against a real backend and record the file hash")
        report.add("18 stale file -> session expired", "MANUAL", "run against a real backend")

    # 23. MCP Inspector (best effort, network dependent).
    inspector = run_inspector(args.binary, env)
    if inspector == "PASS":
        report.add("23 MCP Inspector tools/list", "PASS", "inspector --cli succeeded")
    elif inspector == "SKIP":
        report.add("23 MCP Inspector tools/list", "SKIP", "inspector unavailable (no npx/network)")
    else:
        report.add("23 MCP Inspector tools/list", "FAIL", inspector[:120])

    if server:
        server.shutdown()

    write_report(os.path.join(out_dir, "report.md"), mode, base_url, report)
    print(f"\nartifacts: {out_dir}")
    return 1 if report.failed() else 0


def read_state(server) -> dict | None:
    if server is None:
        return None
    import urllib.request

    port = server.server_address[1]
    try:
        with urllib.request.urlopen(f"http://127.0.0.1:{port}/api/v1/__state", timeout=2) as resp:
            return json.loads(resp.read())
    except Exception:  # noqa: BLE001
        return None


def run_inspector(binary: str, env: dict[str, str]) -> str:
    if shutil.which("npx") is None:
        return "SKIP"
    try:
        result = subprocess.run(  # noqa: S603
            [
                "npx",
                "--yes",
                "@modelcontextprotocol/inspector@0.16.0",
                "--cli",
                binary,
                "mcp",
                "--method",
                "tools/list",
            ],
            env=env,
            capture_output=True,
            text=True,
            timeout=120,
        )
    except (subprocess.TimeoutExpired, OSError):
        return "SKIP"
    if result.returncode == 0 and "list_projects" in result.stdout:
        return "PASS"
    return f"exit={result.returncode}"


def write_report(path: str, mode: str, base_url: str, report: Report) -> None:
    lines = [
        f"# Smoke matrix run ({mode} mode)",
        "",
        f"- mode: {mode}",
        f"- base_url: {base_url}",
        "- generated by scripts/smoke_stdio.sh (scripts/smoke_matrix.py)",
        "",
        "| Item | Status | Detail |",
        "| --- | --- | --- |",
    ]
    for item, status, detail in report.rows:
        lines.append(f"| {item} | {status} | {detail.replace('|', '/')} |")
    lines.append("")
    with open(path, "w", encoding="utf-8") as handle:
        handle.write("\n".join(lines))


if __name__ == "__main__":
    sys.exit(main())
