"""命令行入口：python3 -m engine validate "<style> <scene> <age> [pages] [character] [with:..] [emotion:..] [theme:..]"

输出 JSON：{params, valid, errors, warnings}；参数无效时退出码为 1。
"""
import json
import sys
from dataclasses import asdict

from .rules import create_engine


def main(argv):
    if len(argv) != 3 or argv[1] != "validate":
        print('用法: python3 -m engine validate "<参数>"', file=sys.stderr)
        return 2
    engine = create_engine()
    try:
        params = engine.parse_args(argv[2])
    except ValueError as e:
        print(json.dumps({"params": None, "valid": False, "errors": [f"参数格式错误: {e}"], "warnings": []}, ensure_ascii=False, indent=2))
        return 1
    result = engine.validate(params)
    print(json.dumps({
        "params": asdict(params),
        "valid": result.valid,
        "errors": result.errors,
        "warnings": result.warnings,
    }, ensure_ascii=False, indent=2))
    return 0 if result.valid else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv))
