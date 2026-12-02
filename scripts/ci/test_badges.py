import importlib.util
import unittest
from pathlib import Path

spec = importlib.util.spec_from_file_location(
    "badges", Path(__file__).with_name("badges.py")
)
badges = importlib.util.module_from_spec(spec)
spec.loader.exec_module(badges)


class BadgeTests(unittest.TestCase):
    def test_go_counts_product_statements_once(self):
        profile = "\n".join(
            [
                "mode: atomic",
                "github.com/ishantanu/nines/internal/a/a.go:1.1,2.2 3 1",
                "github.com/ishantanu/nines/internal/a/a.go:3.1,4.2 1 0",
                "github.com/ishantanu/nines/internal/a/a.go:3.1,4.2 1 2",
                "github.com/ishantanu/nines/internal/a/a.go:5.1,6.2 4 0",
                "github.com/ishantanu/nines/integration/e2e/main.go:1.1,2.2 90 0",
            ]
        )
        self.assertEqual(badges.go_percent(profile), 50.0)
        with self.assertRaises(ValueError):
            badges.go_percent("mode: atomic\nnot a block")

    def test_portal_lines(self):
        summary = {"total": {"lines": {"pct": 65.22}}}
        self.assertEqual(badges.portal_percent(summary), 65.22)

    def test_coverage_badge(self):
        self.assertEqual(
            badges.coverage("Go coverage", 67.34),
            {
                "schemaVersion": 1,
                "label": "Go coverage",
                "message": "67.3%",
                "color": "yellow",
            },
        )
        self.assertEqual(badges.colour(85), "brightgreen")
        self.assertEqual(badges.colour(49.9), "red")

    def test_e2e_badge(self):
        self.assertEqual(badges.journeys("success")["message"], "passing")
        for result in ("failure", "cancelled", "skipped"):
            self.assertEqual(badges.journeys(result)["message"], "failing")

    def test_floors(self):
        floors = {"go": 72.9, "portal": 65.2}
        self.assertEqual(badges.below_floor({"go": 72.94, "portal": 65.2}, floors), [])
        self.assertEqual(
            badges.below_floor({"go": 72.8, "portal": 70}, floors),
            ["go 72.8% < 72.9%"],
        )

    def test_floors_never_exceed_the_target(self):
        import json

        floors = json.loads(badges.FLOORS.read_text())
        self.assertEqual(floors["target"], 80)
        for name in ("go", "portal"):
            self.assertLessEqual(floors[name], floors["target"])


if __name__ == "__main__":
    unittest.main()
