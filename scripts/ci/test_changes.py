import importlib.util
import unittest
from pathlib import Path

spec = importlib.util.spec_from_file_location(
    "changes", Path(__file__).with_name("changes.py")
)
changes = importlib.util.module_from_spec(spec)
spec.loader.exec_module(changes)


class ChangesTests(unittest.TestCase):
    def test_documentation_only_pull_requests_skip_integration(self):
        paths = [
            "docs/public/upgrading.md",
            "README.md",
            "CHANGELOG.md",
            "docs/public/brand/nines.svg",
        ]
        self.assertFalse(changes.runs_code("pull_request", paths))

    def test_any_code_runs_everything(self):
        for path in [
            "internal/service/budget.go",
            "web/src/App.tsx",
            ".github/workflows/ci.yml",
            "skills/nines-cli/SKILL.md",
            "deploy/playground/flow.py",
            "go.mod",
            "web/README.md",
            "Makefile",
        ]:
            self.assertTrue(
                changes.runs_code("pull_request", ["docs/public/api.md", path]), path
            )

    def test_pushes_manual_runs_and_unknown_diffs_run_everything(self):
        self.assertTrue(changes.runs_code("push", ["README.md"]))
        self.assertTrue(changes.runs_code("workflow_dispatch", ["README.md"]))
        self.assertTrue(changes.runs_code("pull_request", []))


if __name__ == "__main__":
    unittest.main()
