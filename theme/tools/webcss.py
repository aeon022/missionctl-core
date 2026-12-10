#!/usr/bin/env python3
"""Writes a preset's web palette (Orbiter/Lander admin CSS) from presets/<name>.yaml.

Usage: webcss.py <preset> <style.css> [<style.css> ...]
       webcss.py --check            (all presets with web keys)
Replaces the block that starts with "/* ── <Label> " up to the end of
html[data-scheme="dark"][data-theme="<preset>"] { … }. Only presets with the
web keys (bg0 … accent2) qualify. Fails when a colour is not readable:
text and heading ≥ 7:1, everything else ≥ 4.5:1 on bg0–bg3.
"""
import pathlib, re, sys

PRESETS = pathlib.Path(__file__).resolve().parent.parent / "presets"
WEB = "bg0 bg1 bg2 bg3 line line2 muted mid text heading accent2".split()
ROLE = {"accent": "blue", "jade": "green", "red": "red", "gold": "amber"}


def load(name):
    src = (PRESETS / f"{name}.yaml").read_text()
    def get(key, mode):
        m = re.search(rf'^{key}:\n(?:  .*\n)*?  {mode}: *"(#[0-9a-fA-F]{{6}})"', src, re.M)
        if not m:
            sys.exit(f"{name}: {key}.{mode} missing")
        return m.group(1).lower()
    return {mode: {**{k: get(k, mode) for k in WEB}, **{k: get(v, mode) for k, v in ROLE.items()}}
            for mode in ("light", "dark")}


def lum(h):
    c = [int(h[i:i + 2], 16) / 255 for i in (1, 3, 5)]
    c = [x / 12.92 if x <= 0.03928 else ((x + 0.055) / 1.055) ** 2.4 for x in c]
    return 0.2126 * c[0] + 0.7152 * c[1] + 0.0722 * c[2]


def contrast(a, b):
    hi, lo = sorted((lum(a), lum(b)), reverse=True)
    return (hi + 0.05) / (lo + 0.05)


def check(name, pal):
    bad = []
    for mode, p in pal.items():
        for k in ("text", "heading", "muted", "mid", "accent", "accent2", "jade", "red", "gold"):
            need = 7 if k in ("text", "heading") else 4.5
            for bg in ("bg0", "bg1", "bg2", "bg3"):
                if (r := contrast(p[k], p[bg])) < need:
                    bad.append(f"{mode} {k} {p[k]} on {bg} {p[bg]} = {r:.2f} < {need}")
    if bad:
        sys.exit(f"{name}: not readable\n  " + "\n  ".join(bad))


def rgba(h, a):
    return f"rgba({int(h[1:3], 16)},{int(h[3:5], 16)},{int(h[5:7], 16)},{a})"


def body(p, dark, ind):
    v = {**p, "gold-bg": rgba(p["gold"], .1), "jade-bg": rgba(p["jade"], .1), "accent-bg": rgba(p["accent"], .11),
         "red-bg": rgba(p["red"], .1), "hover-bg": "rgba(255,255,255,.04)" if dark else "rgba(0,0,0,.035)",
         "row-hover": "rgba(255,255,255,.02)" if dark else "rgba(0,0,0,.018)", "td-line": rgba(p["line"], .6)}
    order = ("bg0 bg1 bg2 bg3 line line2 muted mid text heading gold gold-bg jade jade-bg accent accent2 "
             "accent-bg red red-bg hover-bg row-hover td-line").split()
    return "".join(f"{ind}--{k}: {v[k]};\n" for k in order)


def block(name, label, pal):
    L, D, t = pal["light"], pal["dark"], name
    return (f"/* ── {label} (generated from missionctl-core/theme/presets/{name}.yaml, tools/webcss.py) ── */\n"
            f'html[data-theme="{t}"] {{\n{body(D, 1, "  ")}}}\n'
            f'@media (prefers-color-scheme: light) {{\n  html:not([data-scheme="dark"])[data-theme="{t}"] {{\n{body(L, 0, "    ")}  }}\n}}\n'
            f'html[data-scheme="light"][data-theme="{t}"] {{\n{body(L, 0, "  ")}}}\n'
            f'html[data-scheme="dark"][data-theme="{t}"] {{\n{body(D, 1, "  ")}}}\n')


if __name__ == "__main__":
    if sys.argv[1:] == ["--check"]:
        for f in sorted(PRESETS.glob("*.yaml")):
            if re.search(r"^bg0:", f.read_text(), re.M):
                check(f.stem, load(f.stem))
                print(f"{f.stem}: ok")
        sys.exit()
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    name, label = sys.argv[1], sys.argv[1].replace("-", " ").title()
    pal = load(name)
    check(name, pal)
    new = block(name, label, pal)
    for f in map(pathlib.Path, sys.argv[2:]):
        s = f.read_text()
        a = s.index(f"/* ── {label} ")
        b = s.index(f'html[data-scheme="dark"][data-theme="{name}"] {{', a)
        b = s.index("}\n", b) + 2
        f.write_text(s[:a] + new + s[b:])
        print(f"{f}: {name} written")
