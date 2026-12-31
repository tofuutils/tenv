#!/usr/bin/env python3
"""Split README.md into Docusaurus doc files.

Generates doc files from README headings with proper front matter.
"""

import re
import os
import sys
import html

README = "README.md"
OUTDIR = "docs/docs"

# Sections that should not be generated as standalone doc pages
SKIP_SECTIONS = {
    "authors",
    "table-of-contents",
}

ANCHOR_RE = re.compile(r'<a id="([^"]+)"\s*></a>')
HEADING_RE = re.compile(r"^#{1,6}\s")


def slugify(text):
    """Convert a title to a filename/ID slug."""
    text = text.lower().strip()
    text = re.sub(r"[^a-z0-9\s-]", "", text)
    text = re.sub(r"[\s_]+", "-", text)
    text = re.sub(r"-+", "-", text)
    text = text.strip("-")
    return text[:50]


def summary_to_heading(summary_html, level):
    """Convert a <summary><b>Title</b></summary> into a markdown heading."""
    title = re.sub(r"<[^>]+>", "", summary_html).strip()
    title = html.unescape(title)
    title = re.sub(r"\s+", " ", title)
    hashes = "#" * min(max(level, 2), 6)

    # Environment variable names -> code-styled heading
    if re.fullmatch(r"[A-Z][A-Z0-9_]+", title):
        return f"{hashes} `{title}`"

    # Commands/titles containing angle brackets -> wrap in code
    if "<" in title or ">" in title:
        return f"{hashes} `{title}`"

    return f"{hashes} {title}"


def escape_template_literals(text):
    """Wrap ${...} outside of inline code spans in code ticks for MDX.

    MDX evaluates {...} in prose as JavaScript, so wrap the expression in
    inline code instead of letting MDX parse it.
    """
    parts = re.split(r"(`[^`]*`)", text)
    for i, part in enumerate(parts):
        if part.startswith("`") and part.endswith("`") and len(part) >= 2:
            continue  # inline code, MDX treats it literally
        parts[i] = re.sub(r"\$\{[^}]*\}", lambda m: f"`{m.group(0)}`", part)
    return "".join(parts)


def image_attr(tag, name):
    """Extract an attribute value from an HTML tag."""
    match = re.search(rf'\b{name}\s*=\s*"([^"]*)"', tag, flags=re.IGNORECASE)
    return match.group(1) if match else ""


def replace_html_images(text):
    """Convert linked images and standalone images to markdown."""
    def linked_image_repl(match):
        href = match.group(1)
        tag = match.group(2)
        src = image_attr(tag, "src")
        alt = image_attr(tag, "alt")
        return f"[![{alt}]({src})]({href})"

    text = re.sub(
        r'<a\s+[^>]*href="([^"]+)"[^>]*>\s*(<img\b[^>]*>)\s*</a>',
        linked_image_repl,
        text,
        flags=re.IGNORECASE | re.DOTALL,
    )

    def standalone_image_repl(match):
        tag = match.group(0)
        src = image_attr(tag, "src")
        alt = image_attr(tag, "alt")
        return f"![{alt}]({src})"

    text = re.sub(r"<img\b[^>]*>", standalone_image_repl, text, flags=re.IGNORECASE)
    return text


def simplify_content_for_mdx(text):
    """Make content safe for Docusaurus MDX parser.

    - Convert <details>/<summary> blocks into headings (nested under the
      current heading level)
    - Wrap ${...} in code ticks to prevent JS template literal evaluation
    - Convert HTML images to markdown
    - Remove HTML tags that MDX can't handle
    - Keep <a id="..."></a> anchors for link rewriting
    """
    lines = text.split("\n")
    out = []
    in_code = False
    current_level = 2
    # Stack of (details_heading_level, saved_current_level) for open details.
    details_stack = []
    for line in lines:
        if line.strip().startswith("```"):
            in_code = not in_code
            out.append(line)
            continue
        if in_code:
            out.append(line)
            continue

        if line.strip() == "</details>":
            if details_stack:
                _, saved_level = details_stack.pop()
                current_level = saved_level
            continue

        details_match = re.match(
            r'<details[^>]*>\s*<summary>\s*<b>(.*?)</b>\s*</summary>(?:<br\s*/?>)?',
            line,
        )
        if details_match:
            level = min(current_level + 1, 6)
            out.append(summary_to_heading(details_match.group(1), level))
            details_stack.append((level, current_level))
            current_level = level
            continue

        if re.match(r"<details\b", line):
            details_stack.append((None, current_level))
            out.append(line)
            continue

        heading_match = re.match(r"^(#{1,6})\s+(.*)$", line)
        if heading_match:
            level = len(heading_match.group(1))
            if details_stack and details_stack[-1][0] is not None:
                level = min(details_stack[-1][0] + 1, 6)
                line = "#" * level + " " + heading_match.group(2)
            current_level = level
            out.append(line)
            continue

        out.append(line)
    text = "\n".join(out)

    # Remove closing </details> tags (opening details already handled)
    text = re.sub(r"</details>", "", text)

    # Convert HTML images to markdown (before stripping HTML tags)
    text = replace_html_images(text)

    # Wrap ${...} outside inline code so MDX does not evaluate it as JS
    text = escape_template_literals(text)

    # Replace <br> with newlines
    text = text.replace("<br>", "\n")
    text = text.replace("<br/>", "\n")
    text = text.replace("<br />", "\n")

    # Replace <p> tags (keep content)
    text = re.sub(r"<p[^>]*>(.*?)</p>", r"\1", text, flags=re.DOTALL)
    text = re.sub(r"</?p[^>]*>", "", text)

    # Replace <code> with backticks
    text = text.replace("<code>", "`")
    text = text.replace("</code>", "`")

    # Replace <pre> with markdown code fences
    text = text.replace("<pre>", "```\n")
    text = text.replace("</pre>", "\n```")

    # Replace <a href="...">text</a> with just the link text.
    # Keep <a id="..."></a> anchors for the link rewriting pass.
    text = re.sub(r"<a\s+(?=[^>]*\bhref=)[^>]*>([^<]*)</a>", r"\1", text)

    # Remove common formatting HTML tags (keep angle-bracket placeholders)
    text = re.sub(r"</?(?:b|i|strong|em|span|div|center|img|hr|ul|li|ol|sup|sub)(?:\s[^>]*)?/?>", "", text)

    # Remove remaining details/summary tags if any
    text = re.sub(r"</?(?:details|summary)[^>]*>", "", text)

    # Clean up excessive newlines
    text = re.sub(r"\n{3,}", "\n\n", text)
    return text


def split_sections(content):
    """Split content on ## headings into a list of section dicts."""
    parts = re.split(r"(?m)^(## .+)$", content)
    sections = []
    i = 1
    while i < len(parts):
        heading_text = parts[i].strip()
        body_text = parts[i + 1].strip() if i + 1 < len(parts) else ""
        i += 2
        if not heading_text:
            continue
        title = heading_text.lstrip("#").strip()
        slug = slugify(title)
        if not slug:
            continue
        sections.append({"title": title, "slug": slug, "body": body_text})
    return sections


def build_anchor_owner(sections, all_section_slugs):
    """Map each <a id> anchor to the slug of the doc section that owns it."""
    # A section anchor maps to its own doc page.
    owner = {slug: slug for slug in all_section_slugs}
    for idx, section in enumerate(sections):
        slug = section["slug"]
        next_slug = sections[idx + 1]["slug"] if idx + 1 < len(sections) else None
        for match in ANCHOR_RE.finditer(section["body"]):
            anchor = match.group(1)
            if anchor == next_slug:
                # Anchor placed just before the next ## heading.
                owner[anchor] = next_slug
            elif anchor not in owner:
                owner[anchor] = slug
    return owner


def process_body(body, slug, anchor_owner, section_slugs):
    """Attach anchor ids to headings and rewrite intra-README links."""
    lines = []
    pending = []
    for line in body.split("\n"):
        match = ANCHOR_RE.fullmatch(line.strip())
        if match:
            pending.append(match.group(1))
            continue
        if pending:
            if HEADING_RE.match(line):
                attach = None
                for anchor in pending:
                    if anchor_owner.get(anchor) == slug and anchor != slug:
                        attach = anchor
                        break
                if attach and "{/*" not in line:
                    line = line.rstrip() + f" {{/* #{attach} */}}"
                pending = []
            elif line.strip() == "":
                pass
            else:
                pending = []

        # Style command headings like `tenv ...` as inline code.
        heading_match = re.match(r"^(#{2,6}) (tenv\s+[^`].*)$", line)
        if heading_match:
            line = f"{heading_match.group(1)} `{heading_match.group(2)}`"
        lines.append(line)
    text = "\n".join(lines)

    # Rewrite links to README anchors into Docusaurus page/anchor links.
    def link_repl(match):
        anchor = match.group(1)
        owner = anchor_owner.get(anchor)
        if owner is None:
            return match.group(0)
        if anchor in section_slugs:
            # Section headings are page titles and have no anchor id in Docusaurus.
            return f"]({owner}.md)"
        if owner == slug:
            return f"](#{anchor})"
        return f"]({owner}.md#{anchor})"

    text = re.sub(r"\]\(#([A-Za-z0-9_.-]+)\)", link_repl, text)
    return text


def main():
    if not os.path.exists(README):
        print(f"Error: {README} not found", file=sys.stderr)
        sys.exit(1)

    with open(README, "r", encoding="utf-8") as f:
        content = f.read()

    # Find "About The Project" section - start from there
    split_idx = content.find("## About The Project")
    if split_idx == -1:
        split_idx = content.find("## About")

    if split_idx != -1:
        content = content[split_idx:]
    else:
        split_idx = content.find("\n## ")
        if split_idx != -1:
            content = content[split_idx:]

    # Simplify content for MDX compatibility
    content = simplify_content_for_mdx(content)

    # Split by ## headings (top-level sections only)
    all_sections = split_sections(content)
    all_section_slugs = {s["slug"] for s in all_sections}
    sections = [s for s in all_sections if s["slug"] not in SKIP_SECTIONS]

    anchor_owner = build_anchor_owner(all_sections, all_section_slugs)

    os.makedirs(OUTDIR, exist_ok=True)

    # Clear previously generated markdown files
    for name in os.listdir(OUTDIR):
        if name.endswith(".md"):
            os.remove(os.path.join(OUTDIR, name))

    docs_generated = []

    for section in sections:
        title = section["title"]
        slug = section["slug"]
        body = process_body(section["body"], slug, anchor_owner, all_section_slugs)

        filepath = os.path.join(OUTDIR, f"{slug}.md")
        front_matter = f"---\nid: {slug}\ntitle: {title}\nsidebar_label: {title}\n---\n"

        with open(filepath, "w", encoding="utf-8") as f:
            f.write(front_matter + "\n" + body.strip() + "\n")
        docs_generated.append(filepath)
        print(f"Generated: {filepath}")

    if not docs_generated:
        print("No docs sections found. Check README structure.", file=sys.stderr)


if __name__ == "__main__":
    main()
