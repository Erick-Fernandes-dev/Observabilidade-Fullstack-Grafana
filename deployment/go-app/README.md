# API de Clientes em Go com Observabilidade Completa

Esta aplicação é uma simples API REST para cadastro de clientes, desenvolvida em Go e utilizando SQLite como banco de dados.

Seu principal objetivo é demonstrar uma aplicação "perfeitamente" instrumentada dentro da stack de observabilidade da Grafana, aproveitando:
- **Logs Estruturados** com o pacote `log/slog`.
- **Métricas Automáticas** com a instrumentação sem código do Grafana Beyla.
- **Traces Detalhados** com a instrumentação manual do SDK do OpenTelemetry para Go, fornecendo visibilidade até o nível das queries do banco de dados.

## Recursos

- **API REST:**
  - `POST /customers`: Cria um novo cliente.
  - `GET /healthz`: Endpoint para verificação de saúde.
- **Banco de Dados:** SQLite, com o arquivo do banco de dados localizado em `/data/customers.db` dentro do contêiner.
- **Observabilidade Embutida:**
  - **Logs:** Logs em formato JSON enviados para a saída padrão, prontos para serem coletados pelo Alloy e enviados ao Loki.
  - **Traces:** A aplicação é instrumentada com o SDK do OpenTelemetry. Ela envia traces detalhados para o Alloy, incluindo spans para chamadas de banco de dados.
  - **Métricas:** As métricas de RED (Rate, Errors, Duration) são capturadas automaticamente pelo Beyla.

---

## Passo a Passo: Docker e Implantação

Siga os passos abaixo para construir a imagem Docker da aplicação, enviá-la para o registro local e implantá-la no cluster.

### Pré-requisitos

- Docker instalado e em execução.
- Um registro Docker local rodando e conectado à rede do `kind` (conforme o guia de implantação principal do projeto).
- `kubectl` configurado para apontar para seu cluster `kind`.

### 1. Construir a Imagem Docker

Navegue até este diretório (`deployment/go-app`) e execute o comando de build. O Dockerfile multi-stage cuidará de baixar as dependências e compilar a aplicação.

```shell
docker build -t localhost:5000/go-customer-api:latest .
```

### 2. Enviar a Imagem para o Registro Local

Após a construção bem-sucedida, envie a imagem para o registro local para que o cluster `kind` possa acessá-la.

```shell
docker push localhost:5000/go-customer-api:latest
```

### 3. Implantar no Kubernetes

Com a imagem no registro, você pode implantar a aplicação no Kubernetes. O `kustomization.yml` neste diretório já está configurado para implantar no namespace `monitoring`.

```shell
kubectl apply -k .
```
> **Nota:** Se você executar `kubectl apply -k .` do diretório `deployment` principal, esta aplicação também será implantada ou atualizada, pois ela faz parte dos recursos.

---

## Utilizando a API

Após a implantação, o pod `go-customer-api` estará rodando no namespace `monitoring`.

### 1. Acessar a API via Port-Forward

Para interagir com a API a partir da sua máquina, encaminhe a porta do serviço. Execute este comando em um terminal separado:

```shell
kubectl port-forward -n monitoring svc/go-customer-api 8080:8080
```

### 2. Criar um Cliente

Agora, em outro terminal, você pode usar `curl` para enviar uma requisição e criar um novo cliente:

```shell
curl -X POST -H "Content-Type: application/json" \
  -d '{"name":"Fulano de Tal", "email":"fulano@example.com"}' \
  http://localhost:8080/customers
```

Após executar este comando, você poderá ver os logs, traces e métricas correspondentes na sua instância da Grafana.
