#!/usr/bin/env bash
# Configures GitHub branch protection on `main` using the GitHub CLI (`gh`).
# Prerequisites:
#   1. Install gh: https://cli.github.com/
#   2. Authenticate with repo admin rights: gh auth login

set -euo pipefail

REPO="${1:-sidharthhhh/observr}"
BRANCH="${2:-main}"

if ! command -v gh >/dev/null 2>&1; then
    echo "Error: GitHub CLI (gh) is not installed. See documentation/branch_protection.md." >&2
    exit 1
fi

echo "Applying branch protection to ${REPO}:${BRANCH}..."

gh api \
  --method PUT \
  -H "Accept: application/vnd.github+json" \
  "/repos/${REPO}/branches/${BRANCH}/protection" \
  --input - <<'EOF'
{
  "required_status_checks": {
    "strict": true,
    "contexts": [
      "Go Backend Tests",
      "Frontend Build & Lint",
      "SDK Tests",
      "Docker Smoke Test"
    ]
  },
  "enforce_admins": true,
  "required_pull_request_reviews": {
    "dismiss_stale_reviews": true,
    "require_code_owner_reviews": false,
    "required_approving_review_count": 1
  },
  "restrictions": null,
  "required_linear_history": false,
  "allow_force_pushes": false,
  "allow_deletions": false,
  "required_conversation_resolution": true
}
EOF

echo "Branch protection applied to ${REPO}:${BRANCH}."
