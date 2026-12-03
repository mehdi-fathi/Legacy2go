#!/usr/bin/env python3
"""Build a self-contained HTML migration report from .migra Markdown files."""

from __future__ import annotations

import argparse
import html
import re
from datetime import datetime, timezone
from pathlib import Path

ENDPOINT_FILES = (
    ("ENDPOINT-DOC.md", "Endpoint doc"),
    ("plan.md", "Plan"),
    ("checklist.md", "Checklist"),
    ("logic-parity.md", "Logic report"),
    ("response-parity.md", "Golden response sheet"),
    ("report.md", "Report"),
)

PROJECT_FILES = (
    ("LEGACY-PROJECT.md", "Legacy project"),
    ("ROADMAP.md", "Roadmap"),
    ("PRIORITIES.md", "Priorities"),
    ("PROCESS.md", "Process"),
)


def esc(text: str) -> str:
    return html.escape(text, quote=True)


def slug(text: str) -> str:
    return re.sub(r"[^a-z0-9]+", "-", text.lower()).strip("-")


def checklist_counts(text: str) -> tuple[int, int]:
    done = len(re.findall(r"(?m)^- \[[xX]\] ", text))
    todo = len(re.findall(r"(?m)^- \[ \] ", text))
    return done, done + todo


def total_percent(text: str) -> float | None:
    for line in text.splitlines():
        if "Total migrated" not in line:
            continue
        found = re.findall(r"(\d+(?:\.\d+)?)%", line)
        if found:
            return float(found[-1])
    return None


def slice_status(text: str) -> str:
    for line in text.splitlines():
        if "Slice status" not in line or not line.strip().startswith("|"):
            continue
        cells = [c.strip() for c in line.strip().strip("|").split("|")]
        if len(cells) >= 2:
            return re.sub(r"\*+", "", cells[-1]).strip()
    return ""


def inline(text: str, anchors: dict[str, str]) -> str:
    pattern = re.compile(r"(`[^`]+`)|(\*\*[^*]+\*\*)|(\[[^\]]+\]\([^)]+\))")
    out: list[str] = []
    pos = 0
    for match in pattern.finditer(text):
        out.append(esc(text[pos : match.start()]))
        token = match.group(0)
        if token.startswith("`"):
            out.append(f"<code>{esc(token[1:-1])}</code>")
        elif token.startswith("**"):
            out.append(f"<strong>{esc(token[2:-2])}</strong>")
        else:
            label, url = re.match(r"\[([^\]]+)\]\(([^)]+)\)", token).groups()
            href = anchors.get(url, url)
            out.append(f'<a href="{esc(href)}">{esc(label)}</a>')
        pos = match.end()
    out.append(esc(text[pos:]))
    return "".join(out)


def render_markdown(text: str, anchors: dict[str, str]) -> str:
    lines = text.splitlines()
    blocks: list[str] = []
    i = 0
    while i < len(lines):
        line = lines[i]
        if not line.strip():
            i += 1
            continue
        if line.startswith("```"):
            fence: list[str] = []
            i += 1
            while i < len(lines) and not lines[i].startswith("```"):
                fence.append(lines[i])
                i += 1
            i += 1
            blocks.append(f"<pre><code>{esc(chr(10).join(fence))}</code></pre>")
            continue
        if line.startswith("|"):
            rows: list[str] = []
            while i < len(lines) and lines[i].startswith("|"):
                rows.append(lines[i])
                i += 1
            blocks.append(render_table(rows, anchors))
            continue
        if line.startswith(">"):
            quoted: list[str] = []
            while i < len(lines) and lines[i].startswith(">"):
                quoted.append(lines[i].lstrip(">").strip())
                i += 1
            body = "<br>".join(inline(part, anchors) for part in quoted if part)
            blocks.append(f"<blockquote>{body}</blockquote>")
            continue
        heading = re.match(r"^(#{1,4}) (.+)$", line)
        if heading:
            level = min(len(heading.group(1)) + 1, 4)
            blocks.append(f"<h{level}>{inline(heading.group(2), anchors)}</h{level}>")
            i += 1
            continue
        if re.match(r"^[-*] \[[ xX]\] ", line) or re.match(r"^[-*] ", line) or re.match(r"^\d+\. ", line):
            items: list[str] = []
            ordered = bool(re.match(r"^\d+\. ", line))
            while i < len(lines) and (
                re.match(r"^[-*] ", lines[i]) or re.match(r"^\d+\. ", lines[i])
            ):
                raw = lines[i]
                task = re.match(r"^[-*] \[([ xX])\] (.*)$", raw)
                if task:
                    done = task.group(1).lower() == "x"
                    cls = "task done" if done else "task"
                    items.append(
                        f'<li class="{cls}"><span class="box"></span>{inline(task.group(2), anchors)}</li>'
                    )
                else:
                    body = re.sub(r"^([-*]|\d+\.) ", "", raw)
                    items.append(f"<li>{inline(body, anchors)}</li>")
                i += 1
            tag = "ol" if ordered else "ul"
            blocks.append(f"<{tag}>{''.join(items)}</{tag}>")
            continue
        para: list[str] = [line]
        i += 1
        while i < len(lines) and lines[i].strip() and not re.match(
            r"^(#{1,4} |\| |>|```|[-*] |\d+\. )", lines[i]
        ):
            para.append(lines[i])
            i += 1
        blocks.append(f"<p>{inline(' '.join(para), anchors)}</p>")
    return "\n".join(blocks)


def render_table(rows: list[str], anchors: dict[str, str]) -> str:
    parsed = []
    for row in rows:
        cells = [c.strip() for c in row.strip().strip("|").split("|")]
        if cells and all(re.fullmatch(r":?-{3,}:?", c.replace(" ", "")) for c in cells):
            continue
        parsed.append(cells)
    if not parsed:
        return ""
    head, body = parsed[0], parsed[1:]
    html_head = "".join(f"<th>{inline(cell, anchors)}</th>" for cell in head)
    html_body = "".join(
        "<tr>" + "".join(f"<td>{inline(cell, anchors)}</td>" for cell in row) + "</tr>"
        for row in body
    )
    return f"<table><thead><tr>{html_head}</tr></thead><tbody>{html_body}</tbody></table>"


def anchors_for(endpoint_id: str) -> dict[str, str]:
    view = slug(endpoint_id)
    mapping: dict[str, str] = {}
    for name, _label in ENDPOINT_FILES:
        href = f"#{view}/{slug(name.removesuffix('.md'))}"
        mapping[f"./{name}"] = href
        mapping[name] = href
    return mapping


def bar(percent: float | None) -> str:
    if percent is None:
        return '<div class="bar"><span style="width:0%"></span></div>'
    cls = "done" if percent >= 100 else "warn" if percent < 50 else ""
    width = max(0.0, min(percent, 100.0))
    return f'<div class="bar {cls}"><span style="width:{width:.1f}%"></span></div>'


def read(path: Path) -> str:
    return path.read_text(encoding="utf-8")


def subnav(view_id: str, docs: list[tuple[str, str, str]]) -> str:
    links = "".join(
        f'<a class="subnav" href="#{esc(view_id)}/{esc(doc_id)}">{esc(label)}</a>'
        for doc_id, label, _body in docs
    )
    return f'<div class="sub">{links}</div>' if links else ""


def panes(docs: list[tuple[str, str, str]]) -> str:
    if not docs:
        return '<p class="muted">No Markdown for this page yet.</p>'
    return "".join(
        f'<article class="pane" data-doc="{esc(doc_id)}" hidden>{body}</article>'
        for doc_id, _label, body in docs
    )


def build(migra: Path) -> str:
    migration = migra / "migration"
    endpoints = sorted(p for p in migration.iterdir() if p.is_dir()) if migration.is_dir() else []
    cards: list[str] = []
    percents: list[float] = []
    side_groups: list[str] = []
    views: list[str] = []

    for folder in endpoints:
        endpoint_id = folder.name
        view_id = slug(endpoint_id)
        plan = folder / "plan" if (folder / "plan").is_dir() else folder
        report_text = read(plan / "report.md") if (plan / "report.md").is_file() else ""
        check_text = read(plan / "checklist.md") if (plan / "checklist.md").is_file() else ""
        percent = total_percent(report_text) if report_text else None
        done, total = checklist_counts(check_text) if check_text else (0, 0)
        status = slice_status(report_text) if report_text else ""
        if percent is not None:
            percents.append(percent)
        check_label = f"{done}/{total} checks" if total else "no checklist"
        pct_label = "—" if percent is None else f"{percent:g}%"
        endpoint_docs_nav: list[tuple[str, str, str]] = []
        cards.append(
            f'<a class="card" href="#{esc(view_id)}">'
            f"<strong>{esc(endpoint_id)}</strong>"
            f'<div class="pct">{esc(pct_label)}</div>'
            f"{bar(percent)}"
            f'<div class="muted">{esc(check_label)}'
            + (f" · {esc(status)}" if status else "")
            + "</div></a>"
        )

        link_map = anchors_for(endpoint_id)
        parity_html = migra / "verification" / endpoint_id / "response-parity" / "report.html"
        parity_rel = ""
        if parity_html.is_file():
            parity_rel = (Path("..") / "verification" / endpoint_id / "response-parity" / "report.html").as_posix()
            link_map["response-parity report"] = parity_rel

        docs: list[tuple[str, str, str]] = endpoint_docs_nav
        for name, label in ENDPOINT_FILES:
            path = plan / name
            doc_id = slug(name.removesuffix(".md"))
            if not path.is_file():
                docs.append((doc_id, label, f'<p class="missing-file">Missing {esc(name)}</p>'))
                continue
            docs.append((doc_id, label, render_markdown(read(path), link_map)))
        for extra_dir, extra_label in (("analysis", "Analysis"), ("graph", "Graph")):
            extra = folder / extra_dir
            if not extra.is_dir():
                continue
            for path in sorted(extra.glob("*.md")):
                doc_id = slug(f"{extra_dir}-{path.stem}")
                docs.append((doc_id, f"{extra_label}: {path.stem}", render_markdown(read(path), link_map)))
        if parity_rel:
            docs.append(
                (
                    "response-parity-html",
                    "Golden test report",
                    f'<p class="meta"><a href="{esc(parity_rel)}">Open standalone report</a></p>'
                    f'<iframe class="parity-frame" title="Golden test report {esc(endpoint_id)}" src="{esc(parity_rel)}"></iframe>',
                )
            )

        views.append(
            f'<section class="view" id="{esc(view_id)}" hidden>'
            '<div class="endpoint-head">'
            f"<div><h1>{esc(endpoint_id)}</h1>"
            f'<p class="meta">{esc(pct_label)} migrated · {esc(check_label)}'
            + (f" · {esc(status)}" if status else "")
            + "</p></div>"
            f'<div><div class="pct">{esc(pct_label)}</div>{bar(percent)}</div>'
            "</div>"
            f"{panes(docs)}"
            "</section>"
        )
        side_groups.append(
            f'<div class="group" data-view="{esc(view_id)}">'
            f'<a class="nav" href="#{esc(view_id)}">'
            f"<span>{esc(endpoint_id)}</span>"
            f'<span class="pill">{esc(pct_label)}</span></a>'
            f"{subnav(view_id, docs)}"
            "</div>"
        )

    program = sum(percents) / len(percents) if percents else None
    program_label = "—" if program is None else f"{program:.0f}%"
    project_docs: list[tuple[str, str, str]] = []
    for name, label in PROJECT_FILES:
        path = migra / name
        if path.is_file():
            project_docs.append((slug(name.removesuffix(".md")), label, render_markdown(read(path), {})))
    generated = datetime.now(timezone.utc).strftime("%Y-%m-%d %H:%M UTC")
    overview = (
        '<section class="view" id="overview">'
        '<div class="hero">'
        "<h1>Migration report</h1>"
        f'<p class="meta">Generated {esc(generated)} from Markdown under <code>.migra/</code>. '
        f"{len(endpoints)} endpoint(s).</p>"
        f'<div class="pct">{esc(program_label)}</div>'
        f"{bar(program)}"
        '<p class="muted">Average of each endpoint “Total migrated” in report.md.</p>'
        "</div>"
        f'<div class="cards">{"".join(cards) or "<p class=muted>No endpoint folders under .migra/migration/.</p>"}</div>'
        + (
            panes(project_docs)
            if project_docs
            else '<p class="muted">No project Markdown yet (LEGACY-PROJECT, ROADMAP, PRIORITIES, PROCESS).</p>'
        )
        + "</section>"
    )
    overview_group = (
        '<div class="group open" data-view="overview">'
        '<a class="nav active" href="#overview">Overview</a>'
        f"{subnav('overview', project_docs)}"
        "</div>"
    )
    sidebar = (
        '<aside class="side">'
        '<div class="top"><p class="brand">legacy2go<strong>Migration</strong></p>'
        '<button type="button" id="theme">Light</button></div>'
        '<input id="search" type="search" placeholder="Search endpoints and docs" autocomplete="off">'
        '<p id="search-empty" class="muted" hidden>No matches</p>'
        + overview_group
        + '<p class="nav-label">Endpoints</p>'
        + "".join(side_groups)
        + "</aside>"
    )
    return '<div class="app">' + sidebar + '<div class="stage">' + overview + "".join(views) + "</div></div>"


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--migra", type=Path, required=True)
    parser.add_argument("--template", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    if not args.migra.is_dir():
        raise SystemExit(f"missing knowledge base: {args.migra}")
    template = args.template.read_text(encoding="utf-8")
    page = template.replace("{{title}}", "Migration report").replace("{{content}}", build(args.migra))
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(page, encoding="utf-8")
    print(args.out)


if __name__ == "__main__":
    main()
