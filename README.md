# OTel Reconciler PoC

Minimal proof-of-concept showing OpenTelemetry tracing instrumentation for a `controller-runtime` reconciler — the same pattern needed for [CAPA #2178](https://github.com/kubernetes-sigs/cluster-api-provider-aws/issues/2178).

## What This Does

Simulates a Kubernetes controller reconciliation loop instrumented with OTel spans:

```
MyResource.Reconcile (root span)
├── network.ReconcileNetwork (child span)
│   └── ec2.DescribeVpcs (simulated AWS SDK call)
└── securitygroup.ReconcileSecurityGroups (child span)
```

Uses `stdouttrace` exporter to print spans to stdout, showing the parent-child hierarchy via shared `TraceID` and `Parent.SpanID` references.

## Run

```bash
go run main.go
```

## Sample Output (trimmed)

```json
{
    "Name": "ec2.DescribeVpcs",
    "SpanContext": {
        "TraceID": "5b0f83d080cc8a1f5aac37c314bd8293",
        "SpanID": "26606d16d6964cfe"
    },
    "Parent": {
        "TraceID": "5b0f83d080cc8a1f5aac37c314bd8293",
        "SpanID": "77a92517a3fe8263"
    },
    "ChildSpanCount": 0
}
{
    "Name": "network.ReconcileNetwork",
    "SpanContext": {
        "TraceID": "5b0f83d080cc8a1f5aac37c314bd8293",
        "SpanID": "77a92517a3fe8263"
    },
    "Parent": {
        "TraceID": "5b0f83d080cc8a1f5aac37c314bd8293",
        "SpanID": "cd492195a957e0ac"
    },
    "ChildSpanCount": 1
}
{
    "Name": "MyResource.Reconcile",
    "SpanContext": {
        "TraceID": "5b0f83d080cc8a1f5aac37c314bd8293",
        "SpanID": "cd492195a957e0ac"
    },
    "Attributes": [
        { "Key": "resource.name", "Value": "my-cluster" },
        { "Key": "resource.namespace", "Value": "default" }
    ],
    "ChildSpanCount": 2
}
```

All three spans share the same `TraceID`. The `Parent.SpanID` chain confirms the hierarchy:

- `ec2.DescribeVpcs` → parent is `network.ReconcileNetwork`
- `network.ReconcileNetwork` → parent is `MyResource.Reconcile`

## Relevance to CAPA

In CAPA, the pattern is:

1. **Controller level** (Phase 2): wrap `Reconcile()` — identical to this PoC
2. **Service level** (Phase 3): wrap service methods like `ReconcileNetwork()` — needs `ctx` threading since CAPA's service methods currently take no arguments
3. **AWS SDK level**: `otelaws.AppendMiddlewares` auto-instruments SDK calls — replaces the manual `ec2.DescribeVpcs` span in this PoC
