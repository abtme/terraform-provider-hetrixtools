#!/usr/bin/env python3
"""Generate Terraform Registry docs from the provider schema.

  tofu providers schema -json > schema.json   # with the provider on dev_overrides
  scripts/gendocs.py schema.json

tfplugindocs needs a terraform binary resolving the provider from a registry, which
does not work for a provider that is not published yet; this reads the same schema
directly. Hand-written examples live in scripts/examples/<kind>_<name>.tf.
"""
import json, os, sys

PROVIDER = "hetrixtools"
KEY = "registry.terraform.io/abtme/hetrixtools"
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")

IMPORT = {
    "uptime_monitor": "terraform import hetrixtools_uptime_monitor.example <monitor_id>",
    "blacklist_monitor": "terraform import hetrixtools_blacklist_monitor.example <target>",
    "monitor_maintenance": "terraform import hetrixtools_monitor_maintenance.example <monitor_id>",
    "scheduled_maintenance": "terraform import hetrixtools_scheduled_maintenance.example <monitor_id>/<scheduled_maintenance_id>",
    "server_agent": "terraform import hetrixtools_server_agent.example <monitor_id>",
    "server_agent_warning_policies": "terraform import hetrixtools_server_agent_warning_policies.example <monitor_id>",
    "monitor_private_notes": "terraform import hetrixtools_monitor_private_notes.example <monitor_id>",
    "status_page_monitors": "terraform import hetrixtools_status_page_monitors.example <status_page_id>",
}


def type_name(t):
    if isinstance(t, str):
        return {"string": "String", "number": "Number", "bool": "Boolean"}.get(t, t)
    kind, inner = t[0], t[1]
    word = {"list": "List of", "set": "Set of", "map": "Map of"}.get(kind, kind)
    return f"{word} {type_name(inner)}"


def attr_lines(name, a, level=0):
    flags = []
    if a.get("sensitive"):
        flags.append("sensitive")
    desc = (a.get("description") or "").strip()
    t = a.get("type")
    if "nested_type" in a:
        t = "List of Object"
    line = f"- `{name}` ({type_name(t) if isinstance(t, (str, list)) else t})"
    if desc:
        line += f" {desc}"
    if flags:
        line += f" ({', '.join(flags)})"
    return line


def schema_section(block, path_label=None):
    attrs = block.get("attributes", {})
    req = {k: v for k, v in attrs.items() if v.get("required")}
    opt = {k: v for k, v in attrs.items() if v.get("optional")}
    ro = {k: v for k, v in attrs.items() if v.get("computed") and not v.get("optional") and not v.get("required")}
    out = ["## Schema", ""]
    nested = []
    for title, group in (("Required", req), ("Optional", opt), ("Read-Only", ro)):
        if not group:
            continue
        out += [f"### {title}", ""]
        for k in sorted(group):
            out.append(attr_lines(k, group[k]))
            if "nested_type" in group[k]:
                nested.append((k, group[k]["nested_type"]))
        out.append("")
    for k, nt in nested:
        out += [f"<a id=\"nestedatt--{k}\"></a>", f"### Nested Schema for `{k}`", "", "Read-Only:", ""]
        for nk in sorted(nt["attributes"]):
            out.append(attr_lines(nk, nt["attributes"][nk]))
        out.append("")
    return "\n".join(out)


def example(kind, name):
    p = os.path.join(ROOT, "scripts", "examples", f"{kind}_{name}.tf")
    return open(p).read().strip() if os.path.exists(p) else None


def page(kind, name, block):
    full = f"{PROVIDER}_{name}"
    label = "Resource" if kind == "resource" else "Data Source"
    desc = (block.get("description") or "").strip()
    first = desc.split("\n")[0]
    out = ["---", f'page_title: "{full} {label} - {PROVIDER}"', 'subcategory: ""', "description: |-", f"  {first}", "---", "",
           f"# {full} ({label})", "", desc, ""]
    ex = example(kind, name)
    if ex:
        out += ["## Example Usage", "", "```terraform", ex, "```", ""]
    out.append(schema_section(block))
    if kind == "resource" and name in IMPORT:
        out += ["## Import", "", "Import is supported using the following syntax:", "", "```shell", IMPORT[name], "```", ""]
    return "\n".join(out).rstrip() + "\n"


def main(path):
    d = json.load(open(path))["provider_schemas"][KEY]
    os.makedirs(os.path.join(ROOT, "docs", "resources"), exist_ok=True)
    os.makedirs(os.path.join(ROOT, "docs", "data-sources"), exist_ok=True)
    for name, s in d["resource_schemas"].items():
        short = name[len(PROVIDER) + 1:]
        open(os.path.join(ROOT, "docs", "resources", f"{short}.md"), "w").write(page("resource", short, s["block"]))
    for name, s in d["data_source_schemas"].items():
        short = name[len(PROVIDER) + 1:]
        open(os.path.join(ROOT, "docs", "data-sources", f"{short}.md"), "w").write(page("data_source", short, s["block"]))
    idx = open(os.path.join(ROOT, "scripts", "examples", "provider.tf")).read().strip()
    prov = d["provider"]["block"]
    out = ["---", f'page_title: "Provider: HetrixTools"', 'description: |-',
           "  Manage HetrixTools uptime monitors, blacklist monitors, maintenance, status pages and server agents.", "---", "",
           "# HetrixTools Provider", "", prov["description"], "",
           "This is a community provider, not affiliated with or endorsed by HetrixTools.", "",
           "## Example Usage", "", "```terraform", idx, "```", "",
           "## Notes", "",
           "- HetrixTools requires at least 3 monitoring locations per monitor.",
           "- The v3 read API lags writes by several seconds (up to about a minute for maintenance status), so applies wait for it.",
           "- Contact lists and status pages cannot be created through any HetrixTools API; use the data sources to reference them.",
           "- The legacy v1/v2 API used for monitor writes has a monthly call quota by plan; see the `hetrixtools_account_limits` data source.",
           "", schema_section(prov)]
    open(os.path.join(ROOT, "docs", "index.md"), "w").write("\n".join(out).rstrip() + "\n")


main(sys.argv[1])
