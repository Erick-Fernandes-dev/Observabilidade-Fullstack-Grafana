# Visão Geral do Projeto Grafana Stack no Kubernetes

## 1. O Objetivo Principal

Este projeto funciona como um "laboratório de observabilidade" completo e pronto para uso. Ele permite que qualquer pessoa com Docker e `kubectl` suba uma pilha de monitoramento de nível profissional em sua própria máquina para aprender, experimentar e desenvolver. O foco principal é desmistificar a complexidade da integração entre as várias ferramentas da stack Grafana (Loki, Grafana, Tempo, Mimir, etc.).

## 2. A Arquitetura em Ação (Como as peças se conectam)

O fluxo de trabalho, desde a implantação até a visualização de dados, ocorre da seguinte maneira:

### a. Implantação

1.  **Comando Único:** Você executa `kubectl apply -k ./deployment`.
2.  **Orquestração com Kustomize:** O Kustomize lê o arquivo `deployment/kustomization.yml` principal, que por sua vez referencia os subdiretórios de cada componente (`loki/`, `grafana/`, `app/`, etc.).
3.  **Criação de Recursos:** Todos os recursos do Kubernetes para cada componente são criados no namespace `monitoring`.

### b. Configuração Automática da Grafana

1.  **Criação do Pod:** O `Deployment` da Grafana cria um Pod usando a imagem oficial `grafana/grafana`.
2.  **Provisionamento via ConfigMaps:** Durante a inicialização, o Pod da Grafana utiliza os arquivos de configuração que foram montados a partir de `ConfigMaps`.
3.  **Configuração dos Data Sources:**
    *   O Grafana lê os arquivos no diretório de provisionamento (ex: `/etc/grafana/provisioning/datasources/loki.yaml`).
    *   Ele usa esses arquivos para configurar automaticamente as conexões (Data Sources) com os outros serviços. Por exemplo, ele se conecta ao serviço `loki` no endereço de DNS interno do Kubernetes `http://loki:3100`.
    *   Este processo se repete para **Prometheus, Mimir, Tempo e Pyroscope**.
4.  **Resultado:** Ao final da inicialização, a Grafana está pronta para uso, com todas as fontes de dados configuradas sem nenhuma intervenção manual.

### c. Coleta de Dados da Aplicação

1.  **Aplicação de Exemplo:** O Pod da aplicação de exemplo (FastAPI) está em execução.
2.  **Auto-instrumentação com Beyla:**
    *   O **Beyla** (rodando como um DaemonSet em cada nó do cluster) detecta automaticamente a aplicação em execução.
    *   Ele começa a capturar métricas RED (Rate, Errors, Duration) e a gerar traces das requisições HTTP **sem a necessidade de alterar o código da aplicação**. Isso é possível graças à tecnologia eBPF.
3.  **Agregação com Alloy:**
    *   O **Alloy** (também um DaemonSet) é o coletor principal de telemetria.
    *   Ele coleta os logs `stdout` de todos os Pods no nó.
    *   Ele coleta as métricas e traces gerados pelo Beyla.
    *   Ele também pode buscar métricas diretamente de endpoints Prometheus.
4.  **Roteamento dos Dados:** O Alloy envia os dados coletados para os backends de armazenamento corretos:
    *   **Logs** são enviados para o **Loki**.
    *   **Traces** são enviados para o **Tempo**.
    *   **Métricas** são enviadas para o **Mimir** (armazenamento de longo prazo) e **Prometheus** (curto prazo).

### d. Visualização na Grafana

1.  **Acesso à Interface:** Você acessa a interface web da Grafana (normalmente via `kubectl port-forward`).
2.  **Exploração dos Dados:** Na seção "Explore" da Grafana:
    *   Você pode escolher o Data Source **Loki** e usar a linguagem de consulta `LogQL` para pesquisar os logs da sua aplicação.
    *   Você pode selecionar **Mimir** ou **Prometheus** e usar `PromQL` para visualizar as métricas (ex: taxa de requisições, latência).
    *   Você pode navegar pelos traces no **Tempo** para investigar o caminho e a duração de uma requisição específica através dos serviços.

---

Em suma, o projeto é um exemplo fantástico e funcional de como a pilha de observabilidade da Grafana opera em um ambiente Kubernetes, utilizando as ferramentas mais modernas como **Alloy** e **Beyla** para uma coleta de dados altamente automatizada.
