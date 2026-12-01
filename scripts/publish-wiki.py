#!/usr/bin/env python3
"""Publish wiki/ to the forge wiki of this repo's `origin`, or only check it.

  publish-wiki.py --check   verify every link in wiki/ resolves; write nothing
  publish-wiki.py           check, then push the flattened pages to <origin>.wiki.git

Forge-neutral: the wiki git URL is origin with `.git` replaced by `.wiki.git` (Forgejo, GitHub and
GitLab all use that). Authentication is whatever git is already configured with; token headers belong
in the forge adapter docs, not here. Run from anywhere inside the project's git repo.

wiki/<topic>/<x>.md becomes the page "<Topic>-<X>" because some forges show only top-level pages;
index.md becomes Home, log.md becomes Wiki-Log. Links to other wiki articles are rewritten to page
names; links to other repo files become links to the file on the default branch.
Env: BRANCH (default "main") for file links.
"""
import os
import re
import subprocess
import sys
import tempfile

LINK = re.compile(r"\]\(([^)\s]+)\)")


def git(*args, cwd=None, check=True):
    r = subprocess.run(["git", *args], cwd=cwd, capture_output=True, text=True)
    if check and r.returncode:
        sys.exit(f"git {' '.join(args)} failed: {r.stderr.strip()}")
    return r


root = git("rev-parse", "--show-toplevel").stdout.strip()
wiki_dir = os.path.join(root, "wiki")
origin = git("remote", "get-url", "origin", check=False).stdout.strip()
if not origin:
    sys.exit("FAIL: no `origin` remote. A project needs a remote repository first.")

base = re.sub(r"\.git$", "", origin)
wiki_url = base + ".wiki.git"
m = re.match(r"^(?:ssh://)?git@([^:/]+)[:/](.+)$", base)
web = f"https://{m.group(1)}/{m.group(2)}" if m else re.sub(r"//[^@/]+@", "//", base)
host = re.sub(r"^https?://", "", web).split("/")[0]
branch = os.environ.get("BRANCH", "main")
blob = {True: "/blob/", False: "/src/branch/"}["github" in host]
if "gitlab" in host:
    blob = "/-/blob/"
file_base = f"{web}{blob}{branch}/"


def articles():
    out = []
    for dirpath, _, files in os.walk(wiki_dir):
        out += [os.path.relpath(os.path.join(dirpath, f), wiki_dir) for f in files if f.endswith(".md")]
    return sorted(out)


def page_name(rel):
    if rel == "index.md":
        return "Home"
    if rel == "log.md":
        return "Wiki-Log"
    topic, _, slug = rel[:-3].rpartition("/")
    words = slug.split("-")
    if topic and words[0] != topic:
        words.insert(0, topic.replace("/", "-"))
    return "-".join(w.capitalize() for w in words)


def rewrite(rel, text, errors):
    here = os.path.dirname(os.path.join(wiki_dir, rel))

    def sub(mo):
        target = mo.group(1)
        if re.match(r"^[a-z]+:", target) or target.startswith("#"):
            return mo.group(0)
        path, _, frag = target.partition("#")
        full = os.path.normpath(os.path.join(here, path))
        if not os.path.exists(full):
            errors.append(f"{rel}: broken link {target}")
            return mo.group(0)
        frag = f"#{frag}" if frag else ""
        if full.startswith(wiki_dir + os.sep) and full.endswith(".md"):
            return f"]({page_name(os.path.relpath(full, wiki_dir))}{frag})"
        return f"]({file_base}{os.path.relpath(full, root)}{frag})"

    return LINK.sub(sub, text)


def build():
    errors, pages = [], {}
    index = open(os.path.join(wiki_dir, "index.md")).read() if os.path.exists(os.path.join(wiki_dir, "index.md")) else ""
    if not index:
        errors.append("wiki/index.md is missing")
    for rel in articles():
        if rel not in ("index.md", "log.md") and f"]({rel})" not in index:
            print(f"WARN: {rel} is not listed in wiki/index.md")
        text = open(os.path.join(wiki_dir, rel)).read()
        banner = f"<!-- generated from wiki/{rel} by publish-wiki.py; edit the repo copy, not this page -->\n"
        name = page_name(rel) + ".md"
        if name in pages:
            errors.append(f"{rel}: page name {name} is already taken by another file")
        pages[name] = banner + rewrite(rel, text, errors)
    return pages, errors


pages, errors = build()
for e in errors:
    print("ERROR:", e)
if errors:
    sys.exit(1)
print(f"OK: {len(pages)} pages, all links resolve")
if "--check" in sys.argv:
    sys.exit(0)

with tempfile.TemporaryDirectory() as tmp:
    clone = os.path.join(tmp, "wiki")
    if git("clone", "--quiet", wiki_url, clone, check=False).returncode:
        print("wiki repo does not exist yet; creating it locally (see wiki/forges/forge-adapters.md if the push is rejected)")
        os.makedirs(clone)
        git("init", "--quiet", "-b", "main", cwd=clone)
        git("remote", "add", "origin", wiki_url, cwd=clone)
    for f in os.listdir(clone):
        if f.endswith(".md"):
            os.remove(os.path.join(clone, f))
    for name, text in pages.items():
        with open(os.path.join(clone, name), "w") as fh:
            fh.write(text)
    git("add", "-A", cwd=clone)
    if git("diff", "--cached", "--quiet", cwd=clone, check=False).returncode == 0:
        print("wiki already up to date")
        sys.exit(0)
    sha = git("rev-parse", "--short", "HEAD", cwd=root).stdout.strip()
    git("commit", "--quiet", "-m", f"Publish wiki from {sha}", cwd=clone)
    r = git("push", "origin", "HEAD", cwd=clone, check=False)
    if r.returncode:
        sys.exit(f"push to {wiki_url} failed:\n{r.stderr.strip()}")
    print(f"published {len(pages)} pages to {wiki_url}")
