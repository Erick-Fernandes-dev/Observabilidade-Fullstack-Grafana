# Grafana, Prometheus, Loki, Alloy, Beyla, Tempo, Pyroscope e Mimir (LGTM+)

[Loki](https://grafana.com/oss/loki/) é um sistema de agregação de logs multilocatário, altamente disponível e escalável horizontalmente, inspirado no Prometheus. Ele foi projetado para ser muito econômico e fácil de operar, pois não indexa o conteúdo dos logs, mas sim um conjunto de rótulos para cada fluxo de log.

[Alloy](https://grafana.com/docs/alloy/latest/introduction/) é uma distribuição flexível, de alto desempenho e neutra em relação a fornecedores do OpenTelemetry Collector. É totalmente compatível com os padrões de observabilidade de código aberto mais populares, como OpenTelemetry and Prometheus.

[Beyla](https://grafana.com/docs/beyla/latest/) O Grafana Beyla usa eBPF para inspecionar automaticamente executáveis de aplicações e a camada de rede do sistema operacional, capturando spans de rastreamento (traces) relacionados a transações web e métricas de Duração de Erros de Taxa (RED) para serviços Linux HTTP/S e gRPC. *Toda a captura de dados ocorre sem qualquer modificação no código ou na configuração da aplicação*.
> [!WARNING]
> [Beyla](https://grafana.com/docs/beyla/latest/security/) precisa de acesso a várias interfaces do Linux para instrumentar aplicações, carregar programas eBPF e gerenciar filtros de interface de rede; essas operações exigem permissões elevadas.

[Promtail](https://grafana.com/docs/loki/latest/clients/promtail/) é um agente que envia o conteúdo dos logs locais para uma instância privada do Grafana Loki ou para a Grafana Cloud.
> [!NOTE]
> O [Alloy](https://grafana.com/docs/loki/latest/setup/migrate/migrate-to-alloy/) é um substituto para o Promtail; ele essencialmente substitui o coletor/raspador de logs que tradicionalmente usava o Promtail, o Grafana Agent ou o OTel Agent.

[Tempo](https://grafana.com/oss/tempo/) é um backend de rastreamento distribuído de código aberto, fácil de usar e de alta escalabilidade. O Tempo é econômico, exigindo apenas armazenamento de objetos para operar, e é profundamente integrado com Grafana, Prometheus e Loki. O Tempo pode ingerir protocolos de rastreamento de código aberto comuns, incluindo Jaeger, Zipkin e OpenTelemetry.

[Mimir](https://grafana.com/oss/mimir/) permite escalar métricas para 1 bilhão de séries ativas e além, com alta disponibilidade, multilocação, armazenamento durável e desempenho de consulta ultrarrápido em longos períodos de tempo.

[Pyroscope](https://grafana.com/docs/pyroscope/latest/) é um sistema de agregação de profiling contínuo e multilocatário, alinhando seu design arquitetônico com o Grafana Mimir, Grafana Loki e Grafana Tempo. Essa integração permite uma correlação coesa de dados de profiling com métricas, logs e traces existentes.


Estou assumindo que você já está familiarizado com a [Stack Grafana](https://grafana.com/about/grafana-stack/).

## Pré-requisitos
- Cluster Kubernetes >= v1.28
- Familiaridade com a Stack Grafana
- Observabilidade
- ...
- Lucro?

## Diagrama da Arquitetura

```ascii
┌─────────────────────────────────────────────────────────────────────────────┐
│                           PAINEL DO GRAFANA                                 │
│  ┌─────────────────────────────────────────────────────────────────────────┐│
│  │                         VISUALIZAÇÃO UNIFICADA                          ││
│  │  📊 Métricas  📝 Logs  🔗 Traces  🔥 Perfis  🚨 Alertas  📈 Dashboards    ││
│  └─────────────────────────────────────────────────────────────────────────┘│
└─────────────────────────────────┬───────────────────────────────────────────┘
                                  │ APIs de Consulta
                                  ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                          BACKENDS DE FONTES DE DADOS                        │
│                                                                             │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │ PROMETHEUS  │  │    MIMIR    │  │    LOKI     │  │    TEMPO    │         │
│  │             │  │             │  │             │  │             │         │
│  │ API PromQL  │  │ API PromQL  │  │ API LogQL   │  │ API TraceQL │         │
│  │ /api/v1/    │  │ /api/v1/    │  │ /loki/api/  │  │ /api/v2/    │         │
│  │             │◄─┤             │◄─┤             │◄─┤             │         │
│  │ Métricas de │  │ Métricas de │  │ Agreg. de   │  │ Rastreamento│         │
│  │ Curto Prazo │  │ Longo Prazo │  │ Logs & Busca│  │ Distribuído │         │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘         │
│                                                                             │
│                           ┌─────────────┐                                   │
│                           │ PYROSCOPE   │                                   │
│                           │             │                                   │
│                           │ API Pprof   │◄─────────────────────────────────-┤
│                           │ /api/v1/    │                                   │
│                           │             │                                   │
│                           │ Profiling   │                                   │
│                           │ Contínuo    │                                   │
│                           └─────────────┘                                   │
└─────────────────────────────┬───────────────────────────────────────────────┘
                              │ Coleta de Dados
                              ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                       AGREGAÇÃO DE TELEMETRIA                               │
│                    ┌─────────────────────────────────┐                      │
│                    │         GRAFANA ALLOY           │                      │
│                    │                                 │                      │
│                    │ • Receptor OTEL (4317/4318)     │                      │
│                    │ • Raspador Prometheus (9090)    │                      │
│                    │ • Processador e Roteador de Log │                      │
│                    │ • Processador e Exportador de Trace │                   │
│                    │ • Coletor e Encaminhador de Perfil │                    │
│                    └─────────────┬───────────────────┘                      │
│                                   │                                         │
│                    ┌──────────────┴───────────────┐                         │
│                    │         BEYLA (eBPF)         │                         │
│                    │  Auto-instrumentação para    │                         │
│                    │  métricas RED e traces       │                         │
│                    └──────────────────────────────┘                         │
└──────────────────────────────────┼──────────────────────────────────────────┘
                                   │ Coleta de Telemetria
                                   ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                           CLUSTER KUBERNETES                                │
│                                                                             │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │ APLICAÇÃO   │  │ APLICAÇÃO   │  │ APLICAÇÃO   │  │SERVIÇOS DE  │         │
│  │   POD A     │  │   POD B     │  │   POD C     │  │OBSERVABILID.│         │
│  │             │  │             │  │             │  │             │         │
│  │ /metrics    │  │ /metrics    │  │ /metrics    │  │ ConfigMaps  │         │
│  │ logs stdout │  │ logs stdout │  │ logs stdout │  │ Services    │         │
│  │ traces OTEL │  │ traces OTEL │  │ traces OTEL │  │ Ingress     │         │
│  │ pprof/:6060 │  │ pprof/:6060 │  │ pprof/:6060 │  │ RBAC        │         │
│  │             │  │             │  │             │  │ Secrets     │         │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘         │
└─────────────────────────────────────────────────────────────────────────────┘

CONSULTAS DE VISUALIZAÇÃO:
==========================
📊 Consulta de Métricas: Grafana → PromQL → Prometheus/Mimir
📝 Consulta de Logs:      Grafana → LogQL  → Loki
🔗 Consulta de Traces:    Grafana → TraceQL→ Tempo  
🔥 Consulta de Perfis:  Grafana → Pprof  → Pyroscope

FLUXO DE COLETA DE DADOS:
=========================
Aplicações → Beyla/Alloy/Promtail → Backends de Armazenamento → Dashboards Grafana

FONTES DE DADOS (DATASOURCES) DO GRAFANA:
=========================================
┌─────────────────┬─────────────────┬──────────────────────────────────────┐
│ FONTE DE DADOS  │ LINGUAGEM DE    │ ENDPOINT                             │
│                 │ CONSULTA        │                                      │
├─────────────────┼─────────────────┼──────────────────────────────────────┤
│ Prometheus      │ PromQL          │ http://prometheus-server:9090        │
│ Mimir           │ PromQL          │ http://mimir:8080/prometheus         │
│ Loki            │ LogQL           │ http://loki:3100                     │
│ Tempo           │ TraceQL         │ http://tempo:3200                    │
│ Pyroscope       │ Pprof           │ http://pyroscope:4100                │
└─────────────────┴─────────────────┴──────────────────────────────────────┘
```

## Implantação

```shell
kubectl apply -k ./deployment
```

Isso implantará os seguintes serviços no namespace `monitoring`:

| Serviço    | Descrição                                                        |
|------------|------------------------------------------------------------------|
| Grafana    | Pré-configurado com Prometheus, Mimir, Loki, Tempo, Pyroscope    |
| Prometheus | Coleta de métricas e armazenamento de curto prazo                |
| Mimir      | Armazenamento de métricas de longo prazo                         |
| Loki       | Agregação e armazenamento de logs                                |
| Alloy      | Coletor de telemetria, envia para Prometheus, Mimir, Loki, Tempo, Pyroscope |
| Beyla      | Auto-instrumentação baseada em eBPF, envia para o Alloy          |
| ~~Promtail~~ | Agente que envia o conteúdo de logs locais para o Grafana Loki   |
| Pyroscope  | Backend de profiling contínuo                                    |
| Tempo      | Backend de rastreamento distribuído                              |

## Configuração

Após a implantação, acesse a interface do Grafana via:

```shell
kubectl port-forward -n monitoring svc/grafana 3000:3000
```
> [!NOTE]
> Se você implantar em um namespace diferente, atualize o namespace do sujeito no `ClusterRoleBinding` para corresponder.

Stack de observabilidade aberta e componível da Grafana [observability stack](https://grafana.com/about/grafana-stack/)

## Por que fazer ou usar isso?

Esta é uma tentativa de desmistificar os diferentes componentes da [Stack LGTM+](https://github.com/grafana/helm-charts/tree/main/charts). Implantar a stack completa pode parecer esmagador; dividi-la em peças menores e componíveis ajudará, esperançosamente, a entender melhor cada serviço e sua configuração.

## Fonte

Nossa fonte mais recente e excelente de **grafana-loki-on-k8s* pode ser encontrada no [GitHub](https://github.com/saidsef/grafana-loki-on-k8s/fork). Faça um fork!

## Contribuindo

Nós :heart: adoraríamos que você contribuísse fazendo um [pull request](https://github.com/saidsef/grafana-loki-on-k8s/pulls).

Por favor, leia o [Guia de Contribuição](./CONTRIBUTING.md) oficial para mais informações sobre como você pode contribuir.
