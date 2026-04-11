#!/usr/bin/env bash
# branch-protection.sh — Apply branch protection rules to main
#
# Prerequisites: gh CLI authenticated as repo admin
# Usage: bash .github/branch-protection.sh
#
# Settings applied:
# - Required status checks: all CI jobs must pass
# - Signed commits required (web UI must also be enabled — see note below)
# - No force push
# - No direct push (PRs only)
# - Required approvals: 1
# - Dismiss stale reviews on new commits

set -euo pipefail

OWNER="qntmchain"
REPO="qntm-protocol"
BRANCH="main"

echo "Applying branch protection to ${OWNER}/${REPO}:${BRANCH}..."

gh api \
  --method PUT \
  "repos/${OWNER}/${REPO}/branches/${BRANCH}/protection" \
  --field required_status_checks='{"strict":true,"contexts":["Go / node","Go / crypto","Go / consensus","Go / wallet","TypeScript / btc-checker","Scan for secrets"]}' \
  --field enforce_admins=true \
  --field required_pull_request_reviews='{"required_approving_review_count":1,"dismiss_stale_reviews":true,"require_code_owner_reviews":true}' \
  --field restrictions=null \
  --field allow_force_pushes=false \
  --field allow_deletions=false

# NOTE: "Require signed commits" must be enabled separately:
# gh api --method POST "repos/${OWNER}/${REPO}/branches/${BRANCH}/commit_signature_protection"
echo "Enabling required signed commits..."
gh api \
  --method POST \
  "repos/${OWNER}/${REPO}/branches/${BRANCH}/commit_signature_protection"

echo "Branch protection applied. Verify at:"
echo "  https://github.com/${OWNER}/${REPO}/settings/branches"
