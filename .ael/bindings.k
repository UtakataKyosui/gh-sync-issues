import ael.impl
import ael.ref

impl.Bind(ref.invariant("project_version_sync")) {
    verified_by = [impl.symbol("TestProjectSync", file="projects_test.go")]
}

impl.Bind(ref.invariant("pull_preserves_plan")) {
    verified_by = [impl.symbol("TestPullPreservesPlan", file="pull_test.go")]
}

impl.Bind(ref.invariant("stacked_pr_order")) {
    verified_by = [impl.symbol("TestStackedPROrder", file="stackorder_test.go")]
}

impl.Bind(ref.invariant("sub_issue_sync")) {
    verified_by = [impl.symbol("TestSubIssueSync", file="subissues_test.go")]
}

impl.Bind(ref.invariant("named_milestones")) {
    verified_by = [impl.symbol("TestMilestoneSync", file="milestones_test.go")]
}

impl.Bind(ref.invariant("validated_issue_plan")) {
    verified_by = [
        impl.symbol("TestIssuePlanValidation", file="plan_test.go")
        impl.symbol("TestPushKeepsCreatedNumberAfterLaterFailure", file="main_test.go")
    ]
}

impl.Bind(ref.component("sync_cli")) {
    owns = [impl.glob("*.go")]
}

impl.Bind(ref.interface("cli")) {
    code = [impl.symbol("run", file="main.go")]
    verified_by = [impl.symbol("TestAELCLIContract", file="ael_contract_test.go")]
}

impl.Bind(ref.interface("issue_yaml")) {
    code = [
        impl.symbol("readIssues", file="main.go")
        impl.symbol("changesFor", file="main.go")
        impl.symbol("writeYAML", file="main.go")
    ]
    verified_by = [impl.symbol("TestAELCLIContract::pull_yaml_round_trip", file="ael_contract_test.go")]
}

impl.Bind(ref.component("sync_cli").operation("push")) {
    code = [impl.symbol("push", file="main.go")]
    verified_by = [
        impl.symbol("TestPushWritesOnlyChangedFieldsAndRecordsCreatedNumber", file="main_test.go")
        impl.symbol("TestPushNoUpdateInput", file="main_test.go")
    ]
}

impl.Bind(ref.component("sync_cli").operation("pull")) {
    code = [
        impl.symbol("githubClient::list", file="github.go")
        impl.symbol("pullInto", file="pull.go")
    ]
    verified_by = [impl.symbol("TestAELCLIContract::pull_yaml_round_trip", file="ael_contract_test.go")]
}

impl.Bind(ref.invariant("dry_run_read_only")) {
    verified_by = [impl.symbol("TestAELCLIContract::dry_run_is_read_only", file="ael_contract_test.go")]
}
