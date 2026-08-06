import sys
import os
from typing import List
from collections import defaultdict

def get_go_type(ft: str) -> str:
    match ft:
        case "Object":
            return "any"
        case "Expr":
            return "*Expr"
        case _:
            return ft

def get_same_fields(fields: List[str]) -> dict[str, List[str]]:
    """ returns param names of the same type in a list """
    fs: List[str] = [f.strip() for f in fields.split(",")]
    same = defaultdict(list) # Type: param_name
    for f in fs:
        ft, fn = f.split(" ")
        ft = get_go_type(ft)
        same[ft].append(fn.capitalize())
    return same

def define_visitor(types: List[str]) -> str:
    contents = "type Visitor interface {\n"
    for t in types:
        tn = t.split(":")[0].strip()
        param = tn[0].lower()
        contents += f"\tVisit{tn}({param} *{tn})\n"
    contents += "}\n"
    return contents


def define_type(class_name: str, fields: List[str]) -> str:
    fm = get_same_fields(fields)
    cm = {tuple(val) : key for key, val in fm.items()}
    contents = f"type {class_name} struct " + "{\n"
    for p, t in cm.items():
        f = ",".join(p)
        contents += f"\t{f} {t}\n"
    contents += "}\n"
    
    # add accept function
    p = class_name[0].lower()
    contents += f"func ({p} *{class_name}) Accept(v Visitor)" + "{\n"
    contents += f"\tv.Visit{class_name}({p})"
    contents += "\n}\n\n"
    return contents

def define_ast(types: List[str]) -> str:
    contents = "package lox\n\n"
    contents += define_visitor(types)
    for body in types:
        class_name = body.split(":")[0].strip()
        fields = body.split(":")[1].strip()
        contents += define_type(class_name, fields)
    return contents

ast_types = define_ast([
    "Binary   : Expr left, Token Operator, Expr right",
    "Grouping : Expr expression",
    "Literal  : Object value",
    "Unary    : Token operator, Expr right",
])
file_path = "./internal/lox/ast_types.go"
file = open(file_path, "w")
file.write(ast_types)
file.close()
