#!/usr/bin/env python3
"""Offline design-only preview generator. Does not change SnapBento or comparison data."""
import argparse
import json
import pathlib
import re

def main():
    p=argparse.ArgumentParser()
    p.add_argument("input",type=pathlib.Path)
    p.add_argument("output",type=pathlib.Path)
    p.add_argument("--palettes",type=pathlib.Path,default=pathlib.Path(__file__).with_name("palettes.json"))
    a=p.parse_args()
    src=a.input.read_text(encoding="utf-8")
    assert src.count("</style>")==1 and "<h1 class=\"brand\">" in src, "expected the approved SnapBento report"
    records=json.loads(a.palettes.read_text(encoding="utf-8"))
    a.output.mkdir(parents=True,exist_ok=False)
    (a.output/("current-"+a.input.name)).write_text(src,encoding="utf-8")
    for name,rec in records.items():
        assert re.fullmatch(r"[a-z-]+",name)
        colors=rec["tokens"]
        for k,v in colors.items():
            assert re.fullmatch(r"[a-z-]+",k)
            assert re.fullmatch(r"#[0-9a-fA-F]{6}|[0-9]{1,3},[0-9]{1,3},[0-9]{1,3}",v)
        css="\n/* design-only palette: "+name+" */\n:root{"+ ";".join("--"+k+":"+v for k,v in colors.items())+";--lift:0 1px 2px rgba(var(--shadow-rgb),.04),0 4px 14px -2px rgba(var(--shadow-rgb),.07);--lift-sm:0 1px 2px rgba(var(--shadow-rgb),.05),0 2px 6px -1px rgba(var(--shadow-rgb),.06)}\n.brand svg rect:first-child{fill:var(--brand-icon)}\n.brand svg rect:last-child{fill:var(--brand-detail)}\n"
        out=src.replace("</style>",css+"</style>",1)
        assert out.split("</style>",1)[1]==src.split("</style>",1)[1], "content changed"
        if a.input.name=="pr.html":
            assert len(out.encode())<=512*1024
        (a.output/(name+"-"+a.input.name)).write_text(out,encoding="utf-8")
if __name__=="__main__":main()
