"""Generate a typed Go entrypoint for each independent solution."""
from pathlib import Path
from typing import Any

from specs import ProblemSpec

HERE = Path(__file__).parent
NODE_TYPES = {"list_node[int]", "balanced_tree[int]", "list[list_node[int]]"}


def parse_binding(b: dict[str, Any], function: str) -> str:
    kind = b["type"]
    source = b["source"]
    if source == "line":
        return f'strings.Split(fixture, "\\n")[{b["line_index"]}]'
    if source == "token":
        value = f'fields[{b["index"]}]'
        if kind == "str":
            return value + ("[0]" if function == "checkMove" and b["name"] == "color" else "")
        return f'{"integer" if kind == "int" else "decimal"}({value})'
    start = str(b.get("start", 0))
    for index in b.get("start_after_count_indices", []):
        start += f" + integer(fields[{index}])"
    if source == "tokens":
        end = str(b.get("end") or "")
        if "count_index" in b:
            end = f'{start} + integer(fields[{b["count_index"]}])'
        values = f"fields[{start}:{end}]"
        return {
            "list[int]": f"intSlice({values})",
            "list[str]": f"byteSlice({values})" if function in ("reverseString", "leastInterval") else values,
            "list[float]": f"benchMap({values},decimal)",
            "list_node[int]": f"makeList(intSlice({values}))",
            "balanced_tree[int]": f"balanced(intSlice({values}))",
        }[kind]
    if source == "matrix_tokens":
        rows = f'integer(fields[{b["rows_index"]}])'
        cols = f'integer(fields[{b["cols_index"]}])'
    else:
        rows = f'integer(fields[{b["count_index"]}])'
        cols = "2" if source == "tuple_tokens" else "-1"
    parser = "intSlice"
    if "str" in kind:
        parser = "stringSlice" if function in ("accountsMerge", "findItinerary") else "byteSlice"
    matrix = f"readRows(fields[{start}:], {rows}, {cols}, {parser})"
    return f"benchMap({matrix}, makeList)" if kind == "list[list_node[int]]" else matrix


def checksum(kind: str, value: str = "result") -> str:
    return {
        "int": f"int({value})", "float": f"milli({value})", "bool": f"asInt({value})",
        "list_int": f"len({value})", "str": f"len({value})",
        "tree_node_int": f"len(treeText({value}))",
    }.get(kind, "len(text())")


def function_body(spec: ProblemSpec) -> str:
    runner = spec.runner
    call = runner["call"]
    mode = call["mode"]
    bindings = runner["input"]["bindings"]
    types = {b["name"]: b["type"] for b in bindings}
    function = spec.function.replace("walls_and_gates", "wallsAndGates")
    setup = "\n".join(f'{b["name"]} := {parse_binding(b, function)}' for b in bindings)
    split = "fields := strings.Fields(fixture)" if any(b["source"] != "line" for b in bindings) else ""
    if mode == "batch":
        return f"""
        {split}
        {setup}
        total := 0
        for i:=0; i<=loops; i++ {{
            count, sum := 0, 0
            for j, v := range {call['items']} {{
                if {function}(v) {{ count++; sum+=j+1 }}
            }}
            if i==0 {{ require(fmt.Sprint(count,sum),expected) }} else {{ total+=count }}
        }}
        return total
        """
    # Match Rust's ownership transfers. Rebuild linked structures from the
    # fixture, and provide a fresh slice for each by-value call.
    args = []
    for name in call["args"]:
        kind = types[name]
        if mode == "mutates_single":
            args.append(name)
        elif kind.startswith(("matrix", "ragged", "list[tuple")):
            args.append(f"copyRows({name})")
        elif kind.startswith("list[") and kind not in NODE_TYPES:
            args.append(f"slices.Clone({name})")
        elif call.get("python_adapter") == "lca_by_value" and name in ("p", "q"):
            args.append(f"findNode(root,{name})")
        else:
            args.append(name)
    invoke = f'{function}({", ".join(args)})'
    if call.get("python_adapter") == "random_list_spec":
        invoke = "randomPairs(copyRandomList(randomList(spec)))"
    if mode == "mutates_single" or call.get("python_adapter") == "mutating_list_node_return_arg":
        invoke += '\nresult := ' + call.get("mutated_arg", "head")
    else:
        invoke = "result := " + invoke

    outside, inside = split, ""
    if mode == "mutates_single":
        outside, inside = "", split + "\n" + setup
    elif NODE_TYPES.intersection(types.values()):
        inside = setup
    else:
        outside += "\n" + setup
    expected = runner["expected"]
    kind = expected["type"]
    normalize = ""
    if expected.get("sort_inner_lists"):
        normalize += "for _, row := range result { slices.Sort(row) }\n"
    if expected.get("sort_result"):
        normalize += {
            "list_list_int": "slices.SortFunc(result,slices.Compare[[]int])",
            "list_list_str": "slices.SortFunc(result,slices.Compare[[]string])",
            "list_tree_node_int": "",
        }.get(kind, "slices.Sort(result)")
    formatter = {
        "int": "fmt.Sprint(result)", "bool": "fmt.Sprint(asInt(result))", "float": "floatText(result)",
        "str": "result", "list_int": "intText(result)", "list_list_int": "bracket(benchMap(result,intText))",
        "list_str": "byteText(result)" if function == "reverseString" else "stringText(result)",
        "list_list_str": "bracket(benchMap(result,byteText))" if function == "solve" else "bracket(benchMap(result,stringText))",
        "list_node_int": "listText(result)", "tree_node_int": "treeText(result)",
        "list_tree_node_int": "stringText(slices.Sorted(slices.Values(benchMap(result,treeText))))",
        "list_bool_index_checksum": "fmt.Sprint(boolStats(result))",
    }[kind]
    accumulate = "total += " + checksum(kind)
    if kind == "list_bool_index_checksum":
        accumulate = "count,sum := boolStats(result); total+=count+sum"
    return f"""
        {outside}
        total := 0
        for i:=0; i<=loops; i++ {{
            {inside}
            {invoke}
            text := func() string {{ return {formatter} }}
            if i==0 {{
                {normalize}
                require(text(),expected)
            }} else {{
                {accumulate}
            }}
        }}
        return total
    """


def object_args(specs: list[Any]) -> str:
    args = []
    for i, arg in enumerate(specs, 1):
        kind = arg if isinstance(arg, str) else arg["type"]
        args.append({
            "int": f"integer(parts[{i}])", "str": f"parts[{i}]",
            "point[int]": f"intSlice(parts[{i}:{i+2}])",
            "list[int]": f"intSlice(parts[{i+1}:])", "list[str]": f"parts[{i+1}:]",
            "balanced_tree[int]": f"balanced(intSlice(parts[{i+1}:]))",
            "matrix[int]": f"readRows(parts[{i+2}:],integer(parts[{i}]),integer(parts[{i+1}]),intSlice)",
        }[kind])
    return ", ".join(args)


def object_body(spec: ProblemSpec) -> str:
    call = spec.runner["call"]
    cases = []
    for name, method in call["methods"].items():
        invoke = f'obj.{name[0].upper()+name[1:]}({object_args(method["args"])})'
        kind = method["result"]
        if kind != "none":
            skip = "if result==nil {continue}" if kind == "tree_node_int" else ""
            invoke = f"result := {invoke}\n{skip}\ncount++; sum+=count*{checksum(kind)}"
        cases.append(f'case "{name}":\n{invoke}')
    return f"""
        total := 0
        for i:=0; i<=loops; i++ {{
            lines := strings.Split(strings.TrimSpace(fixture),"\\n")
            parts := strings.Fields(lines[0])
            if parts[0]=="__init__" {{lines=lines[1:]}}
            obj := Constructor({object_args(call['constructor_args'])})
            count, sum := 0, 0
            for _,line := range lines {{
                parts:=strings.Fields(line)
                if len(parts)==0 {{continue}}
                switch parts[0] {{
                    {chr(10).join(cases)}
                    default: panic("unknown operation: "+parts[0])
                }}
            }}
            if i==0 {{require(fmt.Sprint(count,sum),expected)}} else {{total+=sum}}
        }}
        return total
    """


def render_runner(spec: ProblemSpec, directory: Path) -> list[Path]:
    directory.mkdir(parents=True, exist_ok=True)
    body = object_body(spec) if spec.runner["call"]["mode"] == "object_ops" else function_body(spec)
    runtime = (HERE / "go_runtime.go.txt").read_text()
    runtime += "\nfunc benchmark(fixture,expected string,loops int) int {\n" + body + "\n}\n"
    if spec.runner["call"].get("python_adapter") == "random_list_spec":
        runtime += (HERE / "go_random_list.go.txt").read_text()
    files = {
        "solution.go": spec.source_go.read_text(),
        "runner.go": runtime,
        "nodes.go": (HERE / "go_nodes.go.txt").read_text(),
    }
    for name, text in files.items():
        (directory / name).write_text(text)
    return [directory / name for name in files]
