# Alpha release checklist

1. Confirm the `CI` GitHub workflow is green for the release commit.
2. Run the local fixture demo from the README and inspect `pinecanary diff list latest`.
3. Ensure no database, token, webhook URL, or generated binary is staged.
4. Tag the commit as `v0.1.0-alpha.1` and create a prerelease on GitHub with the verified commit SHA and limitations from the README.

Do not label a release as production-ready until the documented Milestone 2 semantics for grace, missing observations, and late revisions are complete.
