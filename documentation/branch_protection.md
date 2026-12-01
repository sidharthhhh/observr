# Protecting the `main` Branch on GitHub

To prevent broken builds or untested changes from landing on `main`, enable GitHub Branch Protection requiring all CI checks from [.github/workflows/ci.yml](file:///c:/Users/Sidharth/Desktop/Observr/.github/workflows/ci.yml).

---

## Option A: Automated via GitHub CLI (`gh`)

1. Install `gh` and authenticate with admin access to `sidharthhhh/observr`:
   ```bash
   gh auth login
   ```
2. Run the included protection script:
   ```bash
   chmod +x scripts/protect-main-branch.sh
   ./scripts/protect-main-branch.sh sidharthhhh/observr main
   ```

This configures:
- Pull request required before merging (minimum 1 approval, dismiss stale reviews)
- Required status checks (strict — branch must be up-to-date with `main`):
  - `Go Backend Tests`
  - `Frontend Build & Lint`
  - `SDK Tests`
  - `Docker Smoke Test`
- Enforce rules for administrators (`enforce_admins: true`)
- Require conversation resolution before merging
- Block force pushes and branch deletions

---

## Option B: GitHub Web UI

1. Open **Repository → Settings → Branches** (or **Rules → Rulesets**).
2. Click **Add branch protection rule** with **Branch name pattern**: `main`.
3. Enable:
   - **Require a pull request before merging** (Approvals: `1`, **Dismiss stale pull request approvals when new commits are pushed**).
   - **Require status checks to pass before merging** + **Require branches to be up to date before merging**.
   - Select the 4 CI checks: `Go Backend Tests`, `Frontend Build & Lint`, `SDK Tests`, `Docker Smoke Test`.
   - **Require conversation resolution before merging**.
   - **Do not allow bypassing the above settings** (enforce for administrators).
   - Keep **Allow force pushes** and **Allow deletions** unchecked.
4. Save changes.
