"""Exercise release gates without credentials or network access."""

import os
import unittest
from unittest.mock import patch

import release

SHA = "a" * 40


class DraftTests(unittest.TestCase):
    def invoke(self, ref="refs/heads/main", head=SHA, existing="[]"):
        env = {
            "GITHUB_REPOSITORY": "test/project",
            "GITHUB_REF": ref,
            "GITHUB_SHA": SHA,
        }
        with (
            patch.dict(os.environ, env),
            patch.object(release, "verify", return_value=["dist/file.zip"]),
            patch.object(release, "version", return_value="v0.1.0"),
            patch.object(release, "output", side_effect=[SHA, head, existing, ""]),
            patch.object(release.subprocess, "run") as call,
        ):
            release.draft()
            return call

    def test_only_main(self):
        with self.assertRaises(ValueError):
            self.invoke(ref="refs/heads/feature")

    def test_stale_commit(self):
        with self.assertRaises(ValueError):
            self.invoke(head="b" * 40)

    def test_pending_draft(self):
        self.invoke(
            existing='[[{"tag_name":"v0.1.0","draft":true,"html_url":"fixture"}]]'
        ).assert_not_called()

    def test_draft_only(self):
        args = self.invoke().call_args.args[0]
        self.assertIn("--draft", args)
        self.assertEqual(args[args.index("--target") + 1], SHA)
        self.assertIn("dist/file.zip", args)
