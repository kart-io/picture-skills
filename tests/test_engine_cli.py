"""engine 命令行入口测试：python3 -m engine validate "<参数>" """
import json
import pathlib
import subprocess
import sys
import unittest

ROOT = pathlib.Path(__file__).resolve().parent.parent


def run(args: str):
    p = subprocess.run(
        [sys.executable, "-m", "engine", "validate", args],
        cwd=ROOT, capture_output=True, text=True,
    )
    return p.returncode, json.loads(p.stdout)


class EngineCliTest(unittest.TestCase):
    def test_合法参数通过并自动补全页数与角色(self):
        code, out = run("watercolor meadow 4")
        self.assertEqual(code, 0)
        self.assertTrue(out["valid"])
        self.assertEqual(out["params"]["pages"], 3)
        self.assertEqual(out["params"]["character"], "lele")

    def test_解析可选参数(self):
        code, out = run("watercolor kitchen 6 yueyue with:grandma theme:family")
        self.assertEqual(code, 0)
        self.assertEqual(out["params"]["with_characters"], ["grandma"])
        self.assertEqual(out["params"]["theme"], "family")

    def test_非法参数返回错误且退出码为1(self):
        code, out = run("foo bar 20")
        self.assertEqual(code, 1)
        self.assertFalse(out["valid"])
        self.assertEqual(len(out["errors"]), 3)

    def test_非数字年龄返回错误而非崩溃(self):
        code, out = run("watercolor meadow abc")
        self.assertEqual(code, 1)
        self.assertFalse(out["valid"])
        self.assertIn("参数格式错误", out["errors"][0])

    def test_内容安全拦截(self):
        code, out = run("watercolor meadow 5 theme:violence")
        self.assertEqual(code, 1)
        self.assertIn("禁止内容", out["errors"][0])


if __name__ == "__main__":
    unittest.main()
