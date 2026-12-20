# <Action verb> <feature name>

<!-- Copy to <feature-name>.md. Replace placeholders, remove unused sections,
and renumber the steps. Use one example throughout the guide. -->

<Describe when to use this feature and what the reader will see when it works.>

## Before you start

- <Required plugin mode, device strategy, or cluster setup.>
- <Required devices, resource names, permissions, or tools.>

<!-- State where to run commands and which values readers must supply. -->

## 1. Configure <feature name>

<Identify the file, ConfigMap key, or flag to change. Explain which nodes or
workloads are affected and how to save the current settings for rollback.>

```yaml
<Minimal configuration for this example>
```

<!-- Use the correct language for each code block. Link longer examples
from ../../examples/ and explain the fields that affect the result. -->

```bash
<Apply the configuration and wait for the plugin to become ready>
```

## 2. <Perform the task>

<Explain how to trigger the feature, for example by requesting a device in a Pod.>

```bash
<Run the example workload or command>
```

## 3. Verify the result

```bash
<Inspect the affected node, Pod, or device>
```

Expected output

```text
<Show only the lines that demonstrate success>
```

<Explain which value confirms the feature worked and what may vary by cluster.>

## 4. Try <a variation>

<Change one setting, repeat the relevant steps, and explain how the result changes.>

## 5. Clean up

```bash
<Delete resources created for this example>
<Restore the previous configuration and verify the plugin is ready>
```

## Troubleshooting

| Symptom | What to check | How to fix it |
| --- | --- | --- |
| <Observable failure> | <Diagnostic command and what to look for> | <Corrective action> |
