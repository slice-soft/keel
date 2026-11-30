"""Assert what a Keel app exported to an OTel Collector file exporter.

Usage: python3 smoke-check-telemetry.py traces.jsonl metrics.jsonl \
           --resource items [--db-system sqlite ...] [--http-client /path ...]

Checks the behaviour that broke before ss-keel-otel v1.3.0 and
ss-keel-gorm v1.8.0 without any test noticing: span names and status for
client errors and unmatched routes, database spans nested under their
request, and the HTTP server metrics. Each --db-system must have produced
client spans (mongodb, redis, sqlite...); each --http-client is the path of
an outbound HTTP call (OAuth provider) that must be traced inside a request.
"""

import argparse
import json
import sys


def value(v):
    return next(iter(v.values())) if v else None


def load_spans(path):
    spans = []
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            for rs in json.loads(line).get("resourceSpans", []):
                for ss in rs.get("scopeSpans", []):
                    for s in ss.get("spans", []):
                        s["attrs"] = {a["key"]: value(a["value"]) for a in s.get("attributes", [])}
                        s["status_code"] = s.get("status", {}).get("code", 0)
                        spans.append(s)
    return spans


def metric_names(path):
    names = set()
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            for rm in json.loads(line).get("resourceMetrics", []):
                for sm in rm.get("scopeMetrics", []):
                    names.update(m["name"] for m in sm.get("metrics", []))
    return names


def main(traces_path, metrics_path, resource, db_systems, http_clients):
    errors = []
    spans = load_spans(traces_path)
    server = [s for s in spans if s.get("kind") == 2]
    client = [s for s in spans if s.get("kind") == 3]
    by_id = {s["spanId"]: s for s in spans}

    def server_span(name, status):
        return [s for s in server if s["name"] == name and str(s["attrs"].get("http.response.status_code")) == str(status)]

    r = f"/{resource}"
    for name, status in [
        (f"POST {r}", 201),
        (f"GET {r}", 200),
        (f"GET {r}/:id", 200),
        (f"PUT {r}/:id", 200),
        (f"PATCH {r}/:id", 200),
        (f"DELETE {r}/:id", 204),
        (f"GET {r}/:id", 404),
        (f"POST {r}", 422),
        ("GET", 404),
    ]:
        found = server_span(name, status)
        if not found:
            errors.append(f"no server span {name!r} with status {status}")
        elif status < 500 and any(s["status_code"] == 2 for s in found):
            errors.append(f"{name} {status} is marked Error; only 5xx should be")

    for s in server_span("GET", 404):
        if "http.route" in s["attrs"]:
            errors.append("unmatched request carries http.route")

    if not client:
        errors.append("no client spans")
    for system in db_systems:
        if not any(s["attrs"].get("db.system") == system for s in client):
            seen = sorted({str(s["attrs"].get("db.system")) for s in client})
            errors.append(f"no {system} spans (db.system seen: {seen})")
    for path in http_clients:
        if not any(s["attrs"].get("url.path") == path for s in client):
            errors.append(f"no outbound HTTP span for {path}")
    def has_server_ancestor(span):
        seen = set()
        while span.get("parentSpanId") and span["spanId"] not in seen:
            seen.add(span["spanId"])
            span = by_id.get(span["parentSpanId"])
            if span is None:
                return False
            if span.get("kind") == 2:
                return True
        return False

    def describe(span):
        parent = by_id.get(span.get("parentSpanId"))
        where = f"parent {parent['name']!r}" if parent else f"parent {span.get('parentSpanId') or 'none'} not exported"
        what = span["attrs"].get("db.query.text") or span["attrs"].get("db.system") or span["attrs"].get("url.path", "")
        return f"{span['name']} ({what}; {where})"

    orphans = [describe(s) for s in client if not has_server_ancestor(s)]
    if orphans:
        errors.append(f"client spans not nested under a request span: {orphans[:5]}")

    names = metric_names(metrics_path)
    for metric in ("http.server.request.duration", "http.server.active_requests"):
        if metric not in names:
            errors.append(f"metric {metric} not exported (got {sorted(names)})")

    systems = sorted({str(s["attrs"].get("db.system", "http")) for s in client})
    print(f"telemetry: {len(server)} server spans, {len(client)} client spans ({', '.join(systems)}), metrics {sorted(names)}")
    for e in errors:
        print(f"telemetry check failed: {e}", file=sys.stderr)
    return 1 if errors else 0


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("traces")
    parser.add_argument("metrics")
    parser.add_argument("--resource", required=True, help="CRUD resource path without slash, e.g. items")
    parser.add_argument("--db-system", action="append", default=[], help="db.system that must have spans")
    parser.add_argument("--http-client", action="append", default=[], help="url.path of a traced outbound call")
    a = parser.parse_args()
    sys.exit(main(a.traces, a.metrics, a.resource, a.db_system, a.http_client))
