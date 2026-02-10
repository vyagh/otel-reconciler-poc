package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
	ctrl "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// MyReconciler simulates a controller-runtime reconciler instrumented with OTel.
type MyReconciler struct {
	tracer trace.Tracer
}

func (r *MyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	ctx, span := r.tracer.Start(ctx, "MyResource.Reconcile",
		trace.WithAttributes(
			attribute.String("resource.name", req.Name),
			attribute.String("resource.namespace", req.Namespace),
		),
	)
	defer func() {
		if reterr := recover(); reterr != nil {
			span.RecordError(fmt.Errorf("%v", reterr))
			span.SetStatus(codes.Error, "panic")
		}
		span.End()
	}()

	// Simulate reconcileNormal — child span
	if err := r.reconcileNetwork(ctx); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return ctrl.Result{}, err
	}

	// Simulate reconcileSecurityGroups — another child span
	r.reconcileSecurityGroups(ctx)

	return ctrl.Result{}, nil
}

func (r *MyReconciler) reconcileNetwork(ctx context.Context) error {
	ctx, span := r.tracer.Start(ctx, "network.ReconcileNetwork")
	defer span.End()

	// Simulate an AWS SDK call (this is what otelaws would auto-instrument)
	_, childSpan := r.tracer.Start(ctx, "ec2.DescribeVpcs")
	time.Sleep(30 * time.Millisecond)
	childSpan.End()

	return nil
}

func (r *MyReconciler) reconcileSecurityGroups(ctx context.Context) {
	_, span := r.tracer.Start(ctx, "securitygroup.ReconcileSecurityGroups")
	defer span.End()
	time.Sleep(20 * time.Millisecond)
}

func initTracer() (*sdktrace.TracerProvider, error) {
	exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String("capa-otel-poc"),
		)),
	)
	otel.SetTracerProvider(tp)
	return tp, nil
}

func main() {
	tp, err := initTracer()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to init tracer: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = tp.Shutdown(context.Background()) }()

	reconciler := &MyReconciler{
		tracer: otel.Tracer("capa-otel-poc"),
	}

	// Simulate a reconcile request like controller-runtime would dispatch
	req := ctrl.Request{}
	req.Name = "my-cluster"
	req.Namespace = "default"

	fmt.Println("=== Running instrumented reconciliation ===")
	result, err := reconciler.Reconcile(context.Background(), req)
	fmt.Printf("\nResult: %+v, Error: %v\n", result, err)

	// Give the batch exporter time to flush
	time.Sleep(500 * time.Millisecond)
}
