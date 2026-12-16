package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	telebot "gopkg.in/telebot.v3"
)

var (
	TeleToken   = os.Getenv("TELE_TOKEN")
	MetricsHost = os.Getenv("METRICS_HOST") // e.g. otel-collector.monitoring:4317
	logger      = slog.New(slog.NewJSONHandler(os.Stdout, nil))
)

func initOtel(ctx context.Context) (func(context.Context), error) {
	res := resource.NewSchemaless(
		attribute.String("service.name", "kbot"),
		attribute.String("service.version", appVersion),
	)
	te, err := otlptracegrpc.New(ctx, otlptracegrpc.WithEndpoint(MetricsHost), otlptracegrpc.WithInsecure())
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(te), sdktrace.WithResource(res))
	otel.SetTracerProvider(tp)

	me, err := otlpmetricgrpc.New(ctx, otlpmetricgrpc.WithEndpoint(MetricsHost), otlpmetricgrpc.WithInsecure())
	if err != nil {
		return nil, err
	}
	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(me, sdkmetric.WithInterval(10*time.Second))),
		sdkmetric.WithResource(res),
	)
	otel.SetMeterProvider(mp)
	return func(c context.Context) { tp.Shutdown(c); mp.Shutdown(c) }, nil
}

var kbotCmd = &cobra.Command{
	Use:     "kbot",
	Aliases: []string{"start"},
	Short:   "Telegram bot instrumented with OpenTelemetry",
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()
		logger.Info("kbot started", "version", appVersion)

		if MetricsHost != "" {
			shutdown, err := initOtel(ctx)
			if err != nil {
				logger.Error("otel init failed", "err", err)
			} else {
				defer shutdown(ctx)
			}
		}
		tracer := otel.Tracer("kbot")
		counter, _ := otel.Meter("kbot").Int64Counter("kbot_messages",
			metric.WithDescription("Number of processed messages"))

		kbot, err := telebot.NewBot(telebot.Settings{
			Token:  TeleToken,
			Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
		})
		if err != nil {
			logger.Error("check TELE_TOKEN env variable", "err", err)
			os.Exit(1)
		}

		kbot.Handle(telebot.OnText, func(m telebot.Context) error {
			ctx, span := tracer.Start(context.Background(), "handle_message")
			defer span.End()
			traceID := span.SpanContext().TraceID().String()

			payload := m.Message().Payload
			span.SetAttributes(attribute.String("payload", payload))
			counter.Add(ctx, 1, metric.WithAttributes(attribute.String("payload", payload)))
			logger.InfoContext(ctx, "message received", "trace_id", traceID, "text", m.Text())

			_, child := tracer.Start(ctx, "send_reply")
			var err error
			switch payload {
			case "hello":
				err = m.Send(fmt.Sprintf("Hello i'm Kbot %s!", appVersion))
			}
			child.End()

			if err != nil {
				span.RecordError(err)
				logger.Error("send failed", "trace_id", traceID, "err", err)
			} else {
				logger.Info("reply sent", "trace_id", traceID, "payload", payload)
			}
			return err
		})

		kbot.Start()
	},
}

func init() {
	rootCmd.AddCommand(kbotCmd)
}
