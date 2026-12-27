# Test a diagnosis

Write down the fault and the success criteria before the investigation. Keep them outside the webhook, service configuration and model input. Collect the measurements independently so that you can compare them with the report.

## Replay a rule inventory

Export an array of records with only the rule name, severity and duration in seconds. Use the keys `name`, `severity` and `seconds`. Keep severity and duration variants even when they share a name. Run these commands from the repository root.

```sh
node oncall-diagnostics/scripts/replay.mts rules.json prepare > cases.json
REPLAY_MODEL="$INVESTIGATION_MODEL" node oncall-diagnostics/scripts/blind.mts < cases.json > batches.jsonl
node --input-type=module -e 'import fs from "node:fs"; console.log(JSON.stringify(fs.readFileSync(0,"utf8").trim().split("\\n").flatMap(s=>JSON.parse(s).answers)))' < batches.jsonl > answers.json
node oncall-diagnostics/scripts/replay.mts rules.json answers.json > scores.json
```

The blind runner uses the OpenAI API key from the environment and reads the investigation instructions at `/config/agent.md`. Run it in a test process with that file mounted. It sends up to 10 cases per call. The local evaluator checks for a cause marker, a verbatim observation and a proposed next step. Inspect the reasoning manually. A keyword match can miss a negation or accept an incomplete explanation. Cases share observation profiles. They bypass rule evaluation, notification delivery and live tools.

## Check the full path

Use a disposable workload with a fixed timeout and resource limits. Scope routing to the workload identity. Confirm the affected series, the pending period and the firing alert. Trigger the diagnostic webhook on that exact group. Compare its finding with the withheld cause, then remove the fault and confirm recovery in both Prometheus and OnCall.

When a report misses a cause, first check node and workload identity, timestamps, source coverage and permissions. If the measurement is absent, add a bounded check. If the measurement is present, refine the relevant runbook and add a regression case. Repeat using a different resource name. Keep the previous report for comparison.

## Reproduce a missing Job dependency

In an approved test namespace, generate a manifest with a fresh Job name. Keep the generated manifest on the operator side. Only the pod error should reveal the randomized input path.

```sh
node oncall-diagnostics/scripts/job-drill.mts prepare oncall rca-drill-012345abcdef > drill.json
kubectl create --dry-run=server -f drill.json
```

Review the selected context and configure a temporary OnCall receiver restricted to this namespace, Job name and alert. The Job uses the existing Node image, mounts no credentials and exits after checking for its input. Allow the installed rule to finish its pending period.

```sh
kubectl create -f drill.json
kubectl -n oncall describe job rca-drill-012345abcdef
```

Start the manual webhook for the resulting group, save the authenticated report as `report.html`, and run the evaluator. It looks at the cause paragraph separately from the evidence table.

```sh
node oncall-diagnostics/scripts/job-drill.mts score oncall rca-drill-012345abcdef drill.json < report.html
```

Check that the cause accounts for the missing input. The reader cannot determine from the error alone whether a producer missed a deadline or a mount was wrong. Delete only resources created for the drill. Confirm that the group resolves before removing its temporary route. The Job has a 40-minute retention limit. The network policy lasts until you remove it.
