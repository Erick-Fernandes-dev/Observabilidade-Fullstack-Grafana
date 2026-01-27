# Guia de Implantação da Aplicação FastAPI no Kubernetes (Kind)

Este guia documenta o processo passo a passo para criar, conteinerizar e implantar uma aplicação FastAPI em um cluster Kubernetes utilizando Kind e um registro Docker local.

## 1. Visão Geral

O objetivo foi implantar uma aplicação FastAPI simples em um cluster Kubernetes (Kind), garantindo que a imagem Docker da aplicação fosse acessível ao cluster através de um registro Docker local. Também foram criados arquivos de teste e de configuração do Kubernetes.

## 2. Pré-requisitos

Antes de iniciar, certifique-se de ter o seguinte instalado e configurado em seu ambiente:

*   **Docker:** Para construir e gerenciar imagens Docker, bem como para executar o registro local.
*   **Kind (Kubernetes in Docker):** Para criar e gerenciar seu cluster Kubernetes local.
*   **`kubectl`:** Ferramenta de linha de comando para interagir com o cluster Kubernetes.
*   **Python 3.9+ e `pip`:** Para desenvolver e testar a aplicação FastAPI (opcional para testes locais).

### Configuração do Cluster Kind para Registro Local

É **crucial** que seu cluster Kind esteja configurado para permitir a extração de imagens de um registro Docker local (inseguro). Se você ainda não tem um cluster Kind configurado dessa forma, você precisará recriá-lo.

1.  **Crie um arquivo de configuração Kind** (ex: `kind-config.yaml`) com o seguinte conteúdo:

    ```yaml
    kind: Cluster
    apiVersion: kind.x-k8s.io/v1alpha4
    containerdConfigPatches:
    - |-
      [plugins."io.containerd.grpc.v1.cri".registry.mirrors."localhost:5000"]
        endpoint = ["http://registry:5000"]
    ```

2.  **C_rie o cluster Kind_** usando este arquivo de configuração:

    ```bash
    kind create cluster --config kind-config.yaml
    ```
    Se você já tem um cluster, precisará excluí-lo primeiro (`kind delete cluster`) e depois criá-lo novamente com a configuração acima.

## 3. Configuração da Aplicação FastAPI

Crie a estrutura de diretórios e os arquivos da aplicação.

### a. Criar Diretório da Aplicação

```bash
mkdir -p deployment/app
```

### b. `deployment/app/main.py`

Crie o arquivo `main.py` com o seguinte conteúdo:

```python
from fastapi import FastAPI

app = FastAPI()

@app.get("/")
def read_root():
    return {"Hello": "World"}
```

### c. `deployment/app/requirements.txt`

Crie o arquivo `requirements.txt` com as dependências Python:

```
fastapi
uvicorn
pytest
httpx
```

### d. `deployment/app/Dockerfile`

Crie o `Dockerfile` para conteinerizar a aplicação:

```dockerfile
FROM python:3.9-slim

WORKDIR /app

COPY requirements.txt requirements.txt
RUN pip install --no-cache-dir -r requirements.txt

COPY . .

CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "80"]
```

### e. `deployment/app/test_main.py`

Crie o arquivo de teste para a aplicação FastAPI (será usado para testes locais):

```python
from fastapi.testclient import TestClient
from main import app

client = TestClient(app)

def test_read_root():
    response = client.get("/")
    assert response.status_code == 200
    assert response.json() == {"Hello": "World"}
```

## 4. Configuração do Registro Docker Local

Um registro Docker local é necessário para que o cluster Kind possa extrair a imagem da sua máquina local.

### a. Iniciar o Registro Docker

Primeiro, inicie o registro Docker como um contêiner:

```bash
docker run -d -p 5000:5000 --restart=always --name registry registry:2
```

### b. Conectar o Registro à Rede Kind

Conecte o contêiner do registro à rede Docker do Kind para que o cluster possa acessá-lo:

```bash
docker network connect kind registry
```

## 5. Manifestos do Kubernetes

Defina os recursos do Kubernetes necessários para implantar e expor sua aplicação.

### a. `deployment/app/deployment.yml`

Crie o manifesto de Deployment para a aplicação FastAPI. Note que a imagem aponta para o registro local (`localhost:5000`):

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: fastapi-app
spec:
  replicas: 1
  selector:
    matchLabels:
      app: fastapi-app
  template:
    metadata:
      labels:
        app: fastapi-app
    spec:
      containers:
      - name: fastapi-app
        image: localhost:5000/fastapi-app:latest
        imagePullPolicy: IfNotPresent
        ports:
        - containerPort: 80
```

### b. `deployment/app/service.yml`

Crie o manifesto de Service para expor a aplicação dentro do cluster:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: fastapi-app
spec:
  selector:
    app: fastapi-app
  ports:
    - protocol: TCP
      port: 80
      targetPort: 80
```

### c. `deployment/app/kustomization.yml`

Crie o arquivo `kustomization.yml` para a aplicação FastAPI:

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

resources:
- deployment.yml
- service.yml
```

### d. Atualizar `deployment/kustomization.yml` (Principal)

Atualize o arquivo `deployment/kustomization.yml` principal para incluir os novos recursos da aplicação FastAPI:

```yaml
# ... (conteúdo existente) ...
resources:
- namespace.yml
- loki/
- prometheus/
# - promtail/
- tempo/
- mimir/
- grafana/
- alloy/
- pyroscope/
- beyla/
- app/ # Adicione esta linha
```

## 6. Implantação da Aplicação

Com todos os arquivos criados e o registro local configurado, você pode implantar a aplicação.

### a. Construir e Enviar a Imagem para o Registro Local

Construa a imagem Docker e envie-a para o registro local:

```bash
docker build -t localhost:5000/fastapi-app:latest ./deployment/app
docker push localhost:5000/fastapi-app:latest
```

### b. Aplicar os Manifestos do Kubernetes

Aplique os manifestos usando `kubectl kustomize`:

```bash
kubectl apply -k deployment/
```

## 7. Verificação da Implantação

Verifique se os pods da aplicação estão sendo executados corretamente:

```bash
kubectl get pods -n monitoring
```

Você deve ver `fastapi-app-...` com o status `Running`.

### Acessar a Aplicação

Para acessar a aplicação localmente, use o port-forwarding:

```bash
kubectl port-forward -n monitoring svc/fastapi-app 8000:80 &
```
A aplicação estará acessível em `http://localhost:8000`.

## 8. Testes (Opcional)

Se você deseja executar os testes locais fornecidos, siga estas etapas.

### Pré-requisito para Testes Locais

Certifique-se de que o `venv` do Python esteja disponível. Em sistemas Debian/Ubuntu, você pode precisar instalar:

```bash
sudo apt install python3.12-venv # (ou a versão do seu python)
```

### Executar Testes

1.  **Crie e ative um ambiente virtual:**

    ```bash
    python3 -m venv venv
    source venv/bin/activate
    ```

2.  **Instale as dependências:**

    ```bash
    pip install -r deployment/app/requirements.txt
    ```

3.  **Execute os testes:**

    ```bash
    pytest deployment/app/test_main.py
    ```

## 9. Limpeza

Para remover os recursos implantados e o registro local:

### a. Remover Recursos do Kubernetes

```bash
kubectl delete -k deployment/
```
**Nota:** Isso removerá todos os recursos definidos no `kustomization.yml` principal, incluindo Grafana, Loki, Prometheus, etc.

### b. Parar e Remover o Registro Docker Local

```bash
docker stop registry && docker rm registry
```

### c. Remover o Arquivo de Configuração Kind (Opcional)

```bash
rm kind-config.yaml
```

### d. Excluir o Cluster Kind (Opcional)

```bash
kind delete cluster
```
