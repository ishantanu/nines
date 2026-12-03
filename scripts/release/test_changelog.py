import importlib.util
import tempfile
import unittest
from pathlib import Path

spec = importlib.util.spec_from_file_location(
    "changelog", Path(__file__).with_name("changelog.py")
)
changelog = importlib.util.module_from_spec(spec)
spec.loader.exec_module(changelog)

BASE = """# Changelog

## Unreleased

## v1.0.0

### Definitions

- Existing definitions entry.

### Portal

- Existing portal entry.

## v0.9.0

- Older.
"""


def fragment(directory, name, text):
    (directory / name).write_text(text)


class ChangelogTests(unittest.TestCase):
    def test_fragments_join_existing_and_new_sections_in_order(self):
        entries = [
            (None, "Portal", "- New portal entry."),
            (None, "Alerting", "- New alerting entry."),
            (None, "Definitions", "- New definitions entry."),
        ]
        out = changelog.release(BASE, "v1.0.0", entries)
        version = out.split("## v1.0.0")[1].split("## v0.9.0")[0]
        self.assertEqual(
            [line for line in version.splitlines() if line],
            [
                "### Definitions",
                "- Existing definitions entry.",
                "- New definitions entry.",
                "### Alerting",
                "- New alerting entry.",
                "### Portal",
                "- Existing portal entry.",
                "- New portal entry.",
            ],
        )
        self.assertIn("## v0.9.0\n\n- Older.", out)

    def test_a_new_version_goes_below_unreleased(self):
        out = changelog.release(BASE, "v1.1.0", [(None, "Portal", "- Shiny.")])
        self.assertLess(out.index("## Unreleased"), out.index("## v1.1.0"))
        self.assertLess(out.index("## v1.1.0"), out.index("## v1.0.0"))
        self.assertIn("## v1.1.0\n\n### Portal\n\n- Shiny.", out)

    def test_fragments_are_validated(self):
        with tempfile.TemporaryDirectory() as d:
            d = Path(d)
            fragment(d, "README.md", "ignored")
            fragment(d, "a.md", "---\nsection: Portal\n---\n- Good.\n")
            self.assertEqual(len(changelog.fragments(d)), 1)
            for bad in [
                "- No header.\n",
                "---\nsection: Nope\n---\n- Unknown section.\n",
                "---\nsection: Portal\n---\nNot a bullet.\n",
            ]:
                fragment(d, "b.md", bad)
                with self.assertRaises(ValueError):
                    changelog.fragments(d)

    def test_the_repository_fragments_are_valid(self):
        changelog.fragments(changelog.ROOT / "changes")


if __name__ == "__main__":
    unittest.main()
