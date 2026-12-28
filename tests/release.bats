#!/usr/bin/env bats
load webhook_cleanup
# Disposable 2.34.3 lab only. See README for the fixture contract.
setup() {
    : "${TERRAKUBE_BIN:?}" "${TERRAKUBE_API_URL:?}" "${TERRAKUBE_TOKEN:?}"
    : "${ORG_ID:?}" "${WORKSPACE_ID:?}" "${OTHER_WORKSPACE_ID:?}" "${JOB_ID:?}"
    [ "$WORKSPACE_ID" != "$OTHER_WORKSPACE_ID" ]
    export HOME="$BATS_TEST_TMPDIR"
    unset TERRAKUBE_ORGANIZATION TERRAKUBE_ORGANIZATION_ID TERRAKUBE_WORKSPACE TERRAKUBE_WORKSPACE_ID TERRAKUBE_OUTPUT
    template_trigger=
    exemption= policy=
    org=(-o "$ORG_ID")
    ws=("${org[@]}" -w "$WORKSPACE_ID")
    other=("${org[@]}" -w "$OTHER_WORKSPACE_ID")
    action_id= collection= ref= config= v= w= hook= event= first= second= trigger= restore_ws=
    key="cli-$BATS_TEST_NUMBER-$$-$RANDOM"
}

# Bats runs teardown even when an assertion fails. Try every cleanup and
# report failures after the remaining resources have been handled.
teardown() {
    local failed=0
    if [[ -n $trigger ]]; then tk run-trigger delete "${ws[@]}" --id "$trigger" >/dev/null || failed=1; fi
    cleanup() { tk "$@" >/dev/null || failed=1; }
    if [[ -n $exemption ]]; then cleanup policy-exemption delete "${org[@]}" --id "$exemption"; fi
    if [[ -n $policy ]]; then cleanup policy-set delete "${org[@]}" --id "$policy"; fi
    if [[ -n $template_trigger ]]; then cleanup run-trigger delete "${ws[@]}" --id "$template_trigger"; fi
    if [[ -n $restore_ws ]]; then
        cleanup workspace update "${org[@]}" --id "$WORKSPACE_ID" --project "" --description "$original_description"
    fi
    if [[ -n $second ]]; then cleanup project delete "${org[@]}" --id "$second"; fi
    if [[ -n $first ]]; then cleanup project delete "${org[@]}" --id "$first"; fi
    if [[ -n $event ]]; then cleanup webhook-event delete "${parent[@]}" --webhook "$hook" --id "$event"; fi
    if [[ -n $hook ]]; then cleanup webhook delete "${parent[@]}" --id "$hook"; fi
    if [[ -n $w ]]; then
        cleanup workspace update "${org[@]}" --id "$w" --vcs ""
        cleanup workspace delete "${org[@]}" --id "$w"
    fi
    if [[ -n $v ]]; then delete_fixture_vcs "${org[@]}" --id "$v" || failed=1; fi
    if [[ -n $config ]]; then cleanup notification-configuration delete "${org[@]}" --id "$config"; fi
    if [[ -n $ref ]]; then cleanup collection-reference delete "${ws[@]}" --collection "$collection" --id "$ref"; fi
    if [[ -n $collection ]]; then cleanup collection delete "${org[@]}" --id "$collection"; fi
    if [[ -n $action_id ]]; then cleanup action delete --id "$action_id"; fi
    return "$failed"
}

tk() { "$TERRAKUBE_BIN" "$@"; }

@test "organization-wide reads and workspace selection agree" {
    tk job list "${org[@]}" | jq -e --arg id "$JOB_ID" 'any(.[]; .id == $id)'
    tk job list "${ws[@]}" | jq -e --arg id "$JOB_ID" 'any(.[]; .id == $id)'
    tk job list "${other[@]}" | jq -e --arg id "$JOB_ID" 'all(.[]; .id != $id)'
    run tk job create "${org[@]}" --template-reference Plan
    [ "$status" -ne 0 ]
    [[ "$output" == *"--workspace is required"* ]]
}

@test "mismatched workspace cannot mutate or read the selected job" {
    before=$(tk job get "${ws[@]}" --id "$JOB_ID" | jq -S .attributes)
    for op in get update delete; do
        args=()
        if [ "$op" = update ]; then args=(--comments wrong); fi
        run tk job "$op" "${other[@]}" --id "$JOB_ID" "${args[@]}"
        [ "$status" -ne 0 ]
        [[ "$output" == *"selected workspace"* ]]
    done
    after=$(tk job get "${org[@]}" --id "$JOB_ID" | jq -S .attributes)
    [ "$before" = "$after" ]
}

@test "job comment and explicit false survive readback" {
    tk job update "${ws[@]}" --id "$JOB_ID" --comments "$key" --refresh=false
    tk job get "${org[@]}" --id "$JOB_ID" | jq -e --arg key "$key" '.attributes | .comments == $key and .refresh == false'
    tk job update "${ws[@]}" --id "$JOB_ID" --refresh=true
    tk job get "${org[@]}" --id "$JOB_ID" | jq -e --arg key "$key" '.attributes | .comments == $key and .refresh == true'
    tk job update "${ws[@]}" --id "$JOB_ID" --comments ""
    tk job get "${org[@]}" --id "$JOB_ID" | jq -e '.attributes | (.comments // "") == "" and .refresh == true'
}

@test "creation accepts a caller-assigned action ID" {
    tk action create --id "$key" --name "$key" --type text --label Audit --category audit --version 1 --action '{}' --display-criteria '{}' --active=false
    action_id="$key"
    tk action get --id "$key" | jq -e --arg id "$key" '.id == $id and .attributes.active == false'
    tk action update --id "$key" --active=true
    tk action get --id "$key" | jq -e --arg id "$key" '.attributes | .active == true and .name == $id and .label == "Audit"'
    tk action update --id "$key" --active=false --label Changed
    tk action get --id "$key" | jq -e '.attributes | .active == false and .label == "Changed" and .category == "audit"'
}

@test "paged compound response contains only the requested links" {
    tk workspace list "${org[@]}" --sort name --page 1 --page-size 1 --include organization |
        jq -e --arg id "$ORG_ID" '(.data | length) == 1 and (.included | length) == 1 and .included[0].id == $id'
    tk workspace list --all | jq -e --arg id "$WORKSPACE_ID" 'any(.[]; .id == $id)'
}

@test "history, step and evaluation fixtures belong to this job" {
    tk history get "${ws[@]}" --id "${HISTORY_ID:?}" | jq -e --arg j "$JOB_ID" '.attributes.jobReference == $j'
    tk step get "${org[@]}" --job "$JOB_ID" --id "${STEP_ID:?}" | jq -e '.attributes.name == "review"'
    tk policy-evaluation get "${org[@]}" --job "$JOB_ID" --id "${EVALUATION_ID:?}" | jq -e '.attributes.softMandatoryViolations == 1'
}

@test "a soft policy failure can be overridden and read back" {
    parent=("${org[@]}" --job "$JOB_ID" --policy-evaluation "${EVALUATION_ID:?}")
    override=$(tk policy-override create "${parent[@]}" --justification "$key" | jq -er .id)
    tk policy-override get "${parent[@]}" --id "$override" | jq -e --arg key "$key" '.attributes.justification == $key'
}

@test "reference reads and changes stay within the chosen workspace" {
    collection=$(tk collection create "${org[@]}" --name "$key" | jq -er .id)
    ref=$(tk collection-reference create "${ws[@]}" --collection "$collection" --description first | jq -er .id)
    tk collection-reference list "${other[@]}" --collection "$collection" | jq -e 'length == 0'
    run tk collection-reference update "${other[@]}" --collection "$collection" --id "$ref" --description wrong
    [ "$status" -ne 0 ]
    run tk collection-reference delete "${other[@]}" --collection "$collection" --id "$ref"
    [ "$status" -ne 0 ]
    tk collection-reference get "${ws[@]}" --collection "$collection" --id "$ref" | jq -e '.attributes.description == "first"'
}

@test "organization notification cannot be changed through a workspace" {
    config=$(tk notification-configuration create "${org[@]}" --name "$key" --channel-type WEBHOOK --destination-url https://example.invalid/test --active=false | jq -er .id)
    run tk notification-configuration update "${ws[@]}" --id "$config" --name wrong
    [ "$status" -ne 0 ]
    run tk notification-configuration delete "${ws[@]}" --id "$config"
    [ "$status" -ne 0 ]
    tk notification-configuration get "${org[@]}" --id "$config" | jq -e --arg key "$key" '.attributes.name == $key'
}

create_mock_webhook() {
    [[ -n ${GITLAB_MOCK_PORT:-} ]] || skip "requires the disposable GitLab mock"
    [[ $GITLAB_MOCK_PORT =~ ^[0-9]+$ ]]
    mock="http://127.0.0.1:$GITLAB_MOCK_PORT"
    api=http://cli-gitlab:8080
    curl -fsS --max-time 3 -X POST "$mock/allow"
    v=$(tk vcs create "${org[@]}" --name "$key" --description mock --vcs-type GITLAB --connection-type STANDALONE --client-id fixture --client-secret dummy --access-token fixture --endpoint "$api" --vcs-api-url "$api/api/v4" | jq -er .id)
    w=$(tk workspace create "${org[@]}" --name "$key" --source "https://gitlab.invalid/team/$key" --branch main --folder / --iac-type tofu --iac-version 1.12.5 --execution-mode remote --vcs "$v" | jq -er .id)
    parent=("${org[@]}" -w "$w")
    hook=$(tk webhook create "${parent[@]}" --migrated-v2=false | jq -er .id)
    event=$(tk webhook-event create "${parent[@]}" --webhook "$hook" --path '**' --path-type PATTERN --event PUSH --branch main --priority 1 --template-id Plan | jq -er .id)
}

@test "webhook and event IDs survive creation and priority can be zero" {
    # Keep the hook in legacy mode while testing IDs and priority so event
    # writes cannot race shared repository reconciliation during teardown.
    create_mock_webhook
    tk webhook get "${parent[@]}" --id "$hook" | jq -e --arg id "$hook" '.id == $id and .attributes.migratedV2 == false'
    tk webhook-event update "${parent[@]}" --webhook "$hook" --id "$event" --priority 0
    tk webhook-event get "${parent[@]}" --webhook "$hook" --id "$event" | jq -e --arg id "$event" '.id == $id and .attributes.priority == 0'
}

@test "job creation persists target and replacement addresses" {
    j=$(tk job create "${ws[@]}" --template-reference Plan --status cancelled --target-addrs example.one --replace-addrs example.two | jq -er .id)
    tk address list "${org[@]}" --job "$j" | jq -e 'map(.attributes.name) | sort == ["example.one","example.two"]'
    run tk address create "${org[@]}" --job "$j" --name example.three
    [ "$status" -ne 0 ]
    [[ "$output" == *"--target-addrs"* ]]
}

@test "a read-only team can read the job without changing it" {
    if [ -z "${TERRAKUBE_READER_TOKEN:-}" ]; then
        skip "requires a read-only team fixture"
    fi
    before=$(tk job get "${ws[@]}" --id "$JOB_ID" | jq -S .attributes)
    TERRAKUBE_TOKEN="$TERRAKUBE_READER_TOKEN" tk job get "${ws[@]}" --id "$JOB_ID" | jq -e --arg id "$JOB_ID" '.id == $id'
    TERRAKUBE_TOKEN="$TERRAKUBE_READER_TOKEN" run tk job update "${ws[@]}" --id "$JOB_ID" --comments denied
    [ "$status" -ne 0 ]
    [[ "$output" == *403* ]]
    after=$(tk job get "${ws[@]}" --id "$JOB_ID" | jq -S .attributes)
    [ "$before" = "$after" ]
}

@test "workspace project can be linked, preserved, replaced and cleared" {
    original=$(tk workspace get "${org[@]}" --id "$WORKSPACE_ID")
    jq -e '.relationships.project.data == null' <<<"$original"
    original_description=$(jq -r '.attributes.description // ""' <<<"$original")
    first=$(tk project create "${org[@]}" --name "$key-a" | jq -er .id)
    second=$(tk project create "${org[@]}" --name "$key-b" | jq -er .id)
    restore_ws=1
    tk workspace update "${org[@]}" --id "$WORKSPACE_ID" --project "$first"
    TERRAKUBE_ORGANIZATION=unused tk workspace list --all --include " organization , project " |
        jq -e --arg org "$ORG_ID" --arg p "$first" --arg name "$key-a" 'any(.included[]; .id == $org) and any(.included[]; .id == $p and .attributes.name == $name)'
    tk workspace update "${org[@]}" --id "$WORKSPACE_ID" --description "$key"
    tk workspace get "${org[@]}" --id "$WORKSPACE_ID" | jq -e --arg id "$first" '.relationships.project.data.id == $id'
    tk workspace update "${org[@]}" --id "$WORKSPACE_ID" --project "$second"
    tk workspace get "${org[@]}" --id "$WORKSPACE_ID" | jq -e --arg id "$second" '.relationships.project.data.id == $id'
    tk workspace update "${org[@]}" --id "$WORKSPACE_ID" --project ""
    tk workspace get "${org[@]}" --id "$WORKSPACE_ID" | jq -e '.relationships.project.data == null'
}

@test "notification template membership survives omission, replacement and clearing" {
    plan=$(tk template list "${org[@]}" | jq -er '.[] | select(.attributes.name == "Plan") | .id')
    destroy=$(tk template list "${org[@]}" | jq -er '.[] | select(.attributes.name == "Destroy") | .id')
    config=$(tk notification-configuration create "${org[@]}" --name "$key" --channel-type WEBHOOK --destination-url https://example.invalid/test --active=false --templates Plan,Destroy | jq -er .id)
    conf=("${org[@]}" --id "$config")
    links() {
        tk notification-configuration get "${conf[@]}" | jq -ce '[.relationships.templates.data[]?.id] | sort'
    }
    pair=$(jq -cn --arg a "$plan" --arg b "$destroy" '[$a,$b] | sort')
    [ "$(links)" = "$pair" ]
    tk notification-configuration update "${conf[@]}" --description retained
    [ "$(links)" = "$pair" ]
    tk notification-configuration update "${conf[@]}" --templates Plan
    [ "$(links)" = "[\"$plan\"]" ]
    tk notification-configuration update "${conf[@]}" --templates ""
    [ "$(links)" = '[]' ]
}

@test "run trigger template can be replaced and cleared without changing the source" {
    plan=$(tk template list "${org[@]}" | jq -er '.[] | select(.attributes.name == "Plan") | .id')
    destroy=$(tk template list "${org[@]}" | jq -er '.[] | select(.attributes.name == "Destroy") | .id')
    template_trigger=$(tk run-trigger create "${ws[@]}" --source "$OTHER_WORKSPACE_ID" --template Plan --enabled=false | jq -er .id)
    args=("${ws[@]}" --id "$template_trigger")
    check_template() {
        tk run-trigger get "${args[@]}" | jq -e --arg source "$OTHER_WORKSPACE_ID" --arg template "$1" '
            .relationships | .sourceWorkspace.data.id == $source and (.template.data.id // "") == $template'
    }
    check_template "$plan"
    tk run-trigger update "${args[@]}" --enabled=false
    check_template "$plan"
    tk run-trigger update "${args[@]}" --template Destroy
    check_template "$destroy"
    tk run-trigger update "${args[@]}" --template ""
    check_template ""
}

# The mock stores only hook IDs and modes. Reconciliation runs after commit.
wait_for_mode() {
    local attempt
    for attempt in {1..30}; do
        if curl -fsS --max-time 3 "$mock/state" | jq -e --arg mode "$1" '[.[]] == [$mode]' >/dev/null; then
            return 0
        fi
        sleep 1
    done
    curl -fsS --max-time 3 "$mock/state"
    return 1
}

@test "GitLab mock observes shared and legacy hooks and rejects a failed migration" {
    create_mock_webhook
    wait_for_mode v1
    tk webhook update "${parent[@]}" --id "$hook" --migrated-v2=true >/dev/null
    tk webhook get "${parent[@]}" --id "$hook" | jq -e '.attributes.migratedV2 == true'
    wait_for_mode v2

    curl -fsS --max-time 3 -X POST "$mock/reject"
    run tk webhook update "${parent[@]}" --id "$hook" --migrated-v2=false
    curl -fsS --max-time 3 -X POST "$mock/allow"
    [ "$status" -ne 0 ]
    [[ "$output" == *424* ]]
    tk webhook get "${parent[@]}" --id "$hook" | jq -e '.attributes.migratedV2 == true'
    wait_for_mode v2

    tk webhook update "${parent[@]}" --id "$hook" --migrated-v2=false >/dev/null
    tk webhook get "${parent[@]}" --id "$hook" | jq -e '.attributes.migratedV2 == false'
    wait_for_mode v1
}

@test "global run triggers respect filters, includes and destination scope" {
    trigger=$(tk run-trigger create "${ws[@]}" --source "$OTHER_WORKSPACE_ID" --enabled=false | jq -er .id)
    tk run-trigger list "${ws[@]}" | jq -e --arg id "$trigger" 'any(.[]; .id == $id)'
    tk run-trigger list "${other[@]}" | jq -e --arg id "$trigger" 'all(.[]; .id != $id)'
    TERRAKUBE_ORGANIZATION=unused TERRAKUBE_WORKSPACE=unused tk run-trigger list --all --filter "id==$trigger" --sort=-id --include sourceWorkspace |
        jq -e --arg id "$trigger" --arg source "$OTHER_WORKSPACE_ID" '([.data[].id] == [$id]) and any(.included[]; .id == $source)'
    tk run-trigger list --all --filter "id==$trigger;enabled==true" | jq -e 'length == 0'
}

@test "a required policy set cannot be cleared from an exemption" {
    policy=$(tk policy-set create "${org[@]}" --name "$key" --repository https://example.invalid/policy --enforcement-level ADVISORY --global=false | jq -er .id)
    expiry=$(python3 -c 'from datetime import datetime, timezone, timedelta; print((datetime.now(timezone.utc)+timedelta(days=1)).strftime("%Y-%m-%dT%H:%M:%SZ"))')
    exemption=$(tk policy-exemption create "${org[@]}" --policy-set "$policy" --rule test --justification fixture --ticket TEST-1 --expires-at "$expiry" --workspace "$WORKSPACE_ID" | jq -er .id)
    run tk policy-exemption update "${org[@]}" --id "$exemption" --policy-set ""
    [ "$status" -ne 0 ]
    [[ "$output" == *"--policy-set cannot be blank"* ]]
    tk policy-exemption get "${org[@]}" --id "$exemption" | jq -e --arg id "$policy" '.relationships.policySet.data.id == $id'
}
