import ael
import ael.impl
import ael.ref

ael.Invariant("pull_preserves_plan") {
    title = "Keep the release plan when pulling"
    category = "consistency"
    statement = "Pull updates only GitHub's regular fields of numbered entries in a YAML file that has a plan. Plan fields, entry order, unnumbered entries, and numbered entries missing from the pull are kept, new issues are appended, and the managed stacked PR block is not stored in body. A file without a plan is replaced as before."
    scope = [ref.component("sync_cli")]
}

ael.Invariant("project_version_sync") {
    title = "Synchronize Projects v2 items and text fields"
    category = "consistency"
    statement = "Push resolves the user or organization project and validates TEXT fields before writing. Existing items are reused, equal field values are not rewritten, and omitted project settings are preserved. Dry-run only previews additions and updates."
    scope = [ref.component("sync_cli")]
}

ael.Invariant("stacked_pr_order") {
    title = "Show stacked PR order in the parent issue"
    category = "consistency"
    statement = "Push writes direct child links in stacked_prs order inside one managed block of the parent body. Other body text is kept, reruns do not duplicate the block, an omitted key preserves it, and an empty list removes it. Dry-run only previews the order."
    scope = [ref.component("sync_cli")]
}

ael.Invariant("sub_issue_sync") {
    title = "Synchronize sub-issues after numbering"
    category = "consistency"
    statement = "Push links declared parent relationships after issue numbers are known. Existing links are kept and a conflicting parent prevents reassignment. Dry-run only previews links."
    scope = [ref.component("sync_cli")]
}

ael.Invariant("named_milestones") {
    title = "Synchronize named milestones"
    category = "consistency"
    statement = "Push resolves the exact repository milestone title before writing. Omitted milestones are preserved, output shows the title, and pull exports assigned titles."
    scope = [ref.component("sync_cli")]
}

ael.Invariant("validated_issue_plan") {
    title = "Validate the issue plan before writing"
    category = "consistency"
    statement = "YAML IDs are unique and parent references are acyclic. Stacked PR orders contain unique direct child IDs. Push reports recorded issue numbers and incomplete operations on failure."
    scope = [ref.component("sync_cli")]
}

ael.Component("sync_cli") {
    title = "Issue synchronization CLI"
    statement = "Synchronizes GitHub issues with a local YAML file."
    implements = [ref.interface("cli"), ref.interface("issue_yaml")]
    preserves = [
        ref.invariant("validated_issue_plan")
        ref.invariant("named_milestones")
        ref.invariant("sub_issue_sync")
        ref.invariant("stacked_pr_order")
        ref.invariant("project_version_sync")
        ref.invariant("pull_preserves_plan")
        ref.invariant("dry_run_read_only")
    ]
}

ael.Interface("cli") {
    title = "gh sync-issues commands"
    mechanism = "api"
    statement = "Pull takes an output path. Push takes an input path and accepts dry-run and input update options. Both commands accept --repo."
    compatibility = "Preserve the existing gh extension invocation and command options."
}

ael.Interface("issue_yaml") {
    title = "Issue YAML format"
    mechanism = "format"
    statement = "The YAML document is a sequence of issues with number, title, body, assignees, and labels fields."
    compatibility = "Existing issue files remain usable. A number selects an existing issue. A new issue omits number and requires title."
}

ael.Operation(ref.component("sync_cli"), "pull") {
    title = "Pull issues"
    statement = "Fetch issues from the selected repository and write their supported fields to YAML."
    interface = ref.interface("cli")
    post = ["Write a YAML sequence that can be supplied to push."]
    preserves = [ref.invariant("pull_preserves_plan")]
}

ael.Operation(ref.component("sync_cli"), "push") {
    title = "Push issues"
    statement = "Use numbered entries to update existing issues and unnumbered entries to create issues."
    interface = ref.interface("cli")
    post = [
        "An omitted field on an existing issue leaves that field unchanged. An explicit empty list clears assignees or labels."
        "Successful creation records the new number in the input file by default. --no-update-input leaves the input file unchanged."
    ]
    preserves = [ref.invariant("dry_run_read_only")]
}

ael.Invariant("dry_run_read_only") {
    title = "Dry-run is read-only"
    category = "safety"
    statement = "Push with --dry-run or -n may read GitHub data and report proposed changes. It leaves remote issues, remote labels, and the input file unchanged."
    scope = [ref.component("sync_cli")]
}

ael.Operation(ref.component("sync_cli"), "validate_plan") {
    title = "Validate the issue plan"
    statement = "Check IDs, parent references, and stacked PR orders in the YAML before any write."
    interface = ref.interface("cli")
    preserves = [ref.invariant("validated_issue_plan")]
}

ael.Operation(ref.component("sync_cli"), "sync_milestones") {
    title = "Resolve named milestones"
    statement = "Resolve each milestone title to a repository milestone before writing."
    interface = ref.interface("cli")
    preserves = [ref.invariant("named_milestones")]
}

ael.Operation(ref.component("sync_cli"), "sync_sub_issues") {
    title = "Link sub-issues"
    statement = "Plan sub-issue links from declared parents once issue numbers are known."
    interface = ref.interface("cli")
    preserves = [ref.invariant("sub_issue_sync")]
}

ael.Operation(ref.component("sync_cli"), "order_stacked_prs") {
    title = "Write stacked PR order"
    statement = "Plan the managed stacked PR block in each parent issue body."
    interface = ref.interface("cli")
    preserves = [ref.invariant("stacked_pr_order")]
}

ael.Operation(ref.component("sync_cli"), "sync_projects") {
    title = "Sync Projects v2 items"
    statement = "Plan Projects v2 item additions and text field updates for issues."
    interface = ref.interface("cli")
    preserves = [ref.invariant("project_version_sync")]
}
