# kbot — Observability stack (OpenTelemetry · Prometheus · Fluent Bit · Loki · Tempo · Grafana)

## Рівні завдання
| Рівень | Що зроблено | Де |
|---|---|---|
| Junior | docker-compose стек для локального dev | [docker-compose.yaml](docker-compose.yaml) |
| Middle | Стек у Kubernetes (GKE); Fluent Bit DaemonSet збирає логи подів і нод (journald) → Loki | [flux-gitops/clusters/gke/monitoring](https://github.com/g-surkis/flux-gitops/tree/main/clusters/gke/monitoring) |
| Senior | Усе розгорнуто Flux (HelmRelease); OTel Collector розгорнуто OpenTelemetry Operator (CR); kbot експортує метрики по OTLP | otel-operator.yaml, otel-collector.yaml |
| Principal | Наскрізний TraceID: span → лог JSON trace_id → Loki → Tempo → Logs for this trace | [cmd/kbot.go](../cmd/kbot.go) |

## Архітектура
~~~
kbot --OTLP gRPC--> OTel Collector (operator) --> Prometheus (remote write) - метрики
  |                                         \---> Tempo                     - трейси
  \--stdout JSON{trace_id}--> Fluent Bit DaemonSet --> Loki <-- логи нод (journald)
                         Grafana: Prometheus + Loki <-> Tempo (TraceID links)
~~~

## Інструментація kbot
- OpenTelemetry Go SDK: TracerProvider + MeterProvider, OTLP gRPC на METRICS_HOST (otel-collector.monitoring:4317)
- Метрика kbot_messages_total{payload}
- Спани handle_message → send_reply
- Логи log/slog JSON з полем trace_id

## Розгортання
~~~bash
gcloud container clusters create kbot-mon --zone europe-west1-b --num-nodes 2 --machine-type e2-standard-4
flux bootstrap github --owner=g-surkis --repository=flux-gitops --branch=main --path=clusters/gke --personal
kubectl create ns kbot
kubectl -n kbot create secret generic kbot --from-literal=token=$TELE_TOKEN
~~~
Далі Flux сам ставить cert-manager, kube-prometheus-stack, Loki, Tempo, Fluent Bit, OTel Operator + Collector, kbot і дашборд Grafana.

Локально: `cd otel && echo TELE_TOKEN=... > .env && docker compose up -d`, Grafana на :3002.

## Демо
Дашборд kbot observability:

![dashboard](../docs/dashboard.png)

Лог у Loki з TraceID → трейс у Tempo:

![log](../docs/log.png)
![trace](../docs/trace.png)

Метрика в Prometheus:

![metric](../docs/metric.png)
