#!/usr/bin/env bash
# Run only against a disposable local 2.35 API. Discard its database afterwards.
set -euo pipefail
[[ ${TERRAKUBE_API_URL:-} =~ ^http://127\.0\.0\.1:[0-9]+$ && -n ${TERRAKUBE_TOKEN:-} ]] || {
    echo 'Set TERRAKUBE_API_URL to the disposable loopback server and supply TERRAKUBE_TOKEN.' >&2
    exit 1
}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export HOME="$tmp" GNUPGHOME="$tmp/gnupg"
mkdir -m 700 "$GNUPGHOME"
tk() {
    "${TK_BIN:-./terrakube}" "$@" --output json
}
check() {
    jq -e "$1" >/dev/null || { echo "Assertion failed: $1" >&2; exit 1; }
}
suffix=$(od -An -N2 -tx1 /dev/urandom | tr -d " ")
org=$(tk organization create --name "preview-$suffix" --execution-mode remote | jq -er .id)
run_org() {
    tk "$@" -o "$org"
}
run_org team create --name TERRAKUBE_ADMIN --role admin --manage-workspace --manage-collection --manage-provider --manage-job --manage-template >/dev/null
echo "Checking defaults and tags"
tk organization update --id "$org" --managed-in-code-mode warn --project-landing-tab overview --pr-apply-min-requirement APPROVED >/dev/null
tk organization get --id "$org" | check '.attributes | .managedInCodeMode == "warn" and .prApplyMinRequirement == "APPROVED"'
project=$(run_org project create --name "project-$suffix" --owner-team platform --landing-tab teams --default-execution-mode remote --inherit-agent | jq -er .id)
run_org project get --id "$project" | check '.attributes | .landingTab == "teams" and .inheritAgent'
agent=$(run_org agent create --name "agent-$suffix" --url https://agent.invalid | jq -er .id)
tk organization update --id "$org" --default-project-id "$project" --default-agent "$agent" >/dev/null
tk organization get --id "$org" | check ".attributes.default_project_id == \"$project\""
run_org project update --id "$project" --default-terraform-version 1.12.5 --inherit-agent=false --default-agent "agent-$suffix" >/dev/null
run_org project get --id "$project" | check '.attributes.defaultTerraformVersion == "1.12.5"'
run_org project-summary list | check 'length > 0'
tag=$(run_org tag create --name environment | jq -er .id)
assoc=$(run_org project-tag create --project "$project" --tag-id "$tag" --value demo | jq -er .id)
run_org project-tag get --project "$project" --id "$assoc" | check '.attributes.value == "demo"'
echo "Checking workspace settings"
ws=$(run_org workspace create --name "ws-$suffix" --source https://example.invalid/demo.git --branch main --folder / --iac-type tofu --iac-version 1.12.5 --execution-mode remote --project "$project" | jq -er .id)
run_org workspace update --id "$ws" --inherit-execution-mode --inherit-agent --global-remote-state=false --project-remote-state --drift-detection-enabled --drift-schedule-mode NIGHTLY_BATCH --drift-auto-remediate=false >/dev/null
run_org workspace get --id "$ws" | check '.attributes | .inheritExecutionMode and .inheritAgent and .projectRemoteState and .driftDetectionEnabled and .driftAutoRemediate == false'
echo "Checking scope isolation"
col=$(run_org collection create --name shared | jq -er .id)
ref() {
    run_org collection-reference "$@" --collection "$col"
}
ref create --workspace "$ws" >/dev/null
project_ref=$(ref create --project "$project" | jq -er .id)
ref create --scope ORGANIZATION >/dev/null
ref list --workspace "$ws" | check 'length == 1 and .[0].attributes.scope == "WORKSPACE"'
ref list --project "$project" | check 'length == 1 and .[0].attributes.scope == "PROJECT"'
ref list --scope ORGANIZATION | check 'length == 1 and .[0].attributes.scope == "ORGANIZATION"'
if ref delete --scope ORGANIZATION --id "$project_ref" 2>"$tmp/error"; then
    echo "Cross-scope deletion succeeded" >&2
    exit 1
fi
grep -q 'reference does not match' "$tmp/error"
ref update --project "$project" --id "$project_ref" --description tested >/dev/null
ref get --project "$project" --id "$project_ref" | check '.attributes.description == "tested"'
ref delete --project "$project" --id "$project_ref" >/dev/null
echo "Checking notifications"
config=$(run_org notification-configuration create --name drift --channel-type WEBHOOK --destination-url https://example.invalid/test --active=false | jq -er .id)
trigger=$(run_org notification-trigger create --notification-configuration "$config" --event-type DRIFT_DETECTED | jq -er .id)
run_org notification-trigger get --notification-configuration "$config" --id "$trigger" | check '.attributes.eventType == "DRIFT_DETECTED"'
run_org notification-trigger update --notification-configuration "$config" --id "$trigger" --event-type JOB_STATUS --job-status completed >/dev/null
run_org notification-trigger update --notification-configuration "$config" --id "$trigger" --event-type DRIFT_DETECTED >/dev/null
run_org notification-trigger get --notification-configuration "$config" --id "$trigger" | check '.attributes.eventType == "DRIFT_DETECTED"'
echo "Checking announcements"
notice=$(run_org announcement create --title Maintenance --message Testing --severity WARNING --active=false | jq -er .id)
run_org announcement get --id "$notice" | check '.attributes | .severity == "WARNING" and .active == false'
run_org announcement update --id "$notice" --schedule-type SCHEDULED --starts-at 2090-01-01T00:00:00Z --ends-at 2090-01-02T00:00:00Z >/dev/null
run_org announcement get --id "$notice" | check '.attributes.scheduleType == "SCHEDULED"'
run_org announcement delete --id "$notice" >/dev/null
echo "Checking hosted providers"
provider=$(run_org provider create --name preview --hosted | jq -er .id)
run_org provider get --id "$provider" | check '.attributes.hosted'
gpg --batch --passphrase '' --quick-gen-key 'Smoke test <test@example.invalid>' rsa2048 sign 1d
gpg --armor --export >"$tmp/public.asc"
key=$(run_org provider-signing-key create --ascii-armor-file "$tmp/public.asc" --description smoke | jq -er .id)
run_org provider-signing-key get --id "$key" | check '.attributes.description == "smoke"'
run_org provider-signing-key delete --id "$key" >/dev/null
run_org provider-publish-event list >/dev/null
echo "Terrakube 2.35 smoke test passed"
