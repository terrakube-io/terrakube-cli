# Terrakube reconciles shared repository webhooks after the transaction.
# While the orphan still references the VCS, deletion returns HTTP 409.
delete_fixture_vcs() {
    local attempt output
    for attempt in 1 2 3 4 5; do
        if output=$(tk vcs delete "$@" 2>&1); then
            return 0
        fi
        if [[ $attempt == 5 || $output != *"DELETE "*/vcs/*": 409 "* ]]; then
            printf '%s\n' "$output" >&2
            return 1
        fi
        sleep 1
    done
}
