#!/usr/bin/env bats
load webhook_cleanup

setup() {
    calls="$BATS_TEST_TMPDIR/calls"
    touch "$calls"
}

sleep() { :; }

tk() {
    [[ "$*" == "vcs delete --id fixture" ]] || return 2
    echo call >> "$calls"
    if (( $(wc -l < "$calls") <= failures )); then
        echo "Error: DELETE /api/v1/organization/org/vcs/fixture: $code error" >&2
        return 1
    fi
}

@test "successful VCS cleanup runs once" {
    failures=0
    run delete_fixture_vcs --id fixture
    [ "$status" -eq 0 ]
    [ "$(wc -l < "$calls")" -eq 1 ]
}

@test "VCS cleanup retries a transient conflict" {
    failures=2 code=409
    run delete_fixture_vcs --id fixture
    [ "$status" -eq 0 ]
    [ "$(wc -l < "$calls")" -eq 3 ]
}

@test "persistent VCS conflict fails after five attempts" {
    failures=10 code=409
    run delete_fixture_vcs --id fixture
    [ "$status" -eq 1 ]
    [[ "$output" == *"409 error"* ]]
    [ "$(wc -l < "$calls")" -eq 5 ]
}

@test "other VCS errors fail immediately" {
    failures=1 code=403
    run delete_fixture_vcs --id fixture
    [ "$status" -eq 1 ]
    [[ "$output" == *"403 error"* ]]
    [ "$(wc -l < "$calls")" -eq 1 ]
}
