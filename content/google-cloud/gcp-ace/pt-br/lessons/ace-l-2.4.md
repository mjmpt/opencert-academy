---
id: ace-l-2.4
exam: gcp-ace
lang: pt-br
title: "Trabalhando com gcloud, Cloud Shell, APIs e automação"
summary: "Use o gcloud com eficiência: configurações, formatação de saída, filtros, scripts, autenticação para automação e as ferramentas Cloud Shell e Cloud Code."
---

## Cenário

A equipe de operações clica no console para descobrir quais VMs não têm rótulos, e na semana passada alguém parou a VM errada porque duas abas do navegador apontavam para projetos diferentes. Pedem a você uma forma repetível e automatizável de inspecionar e alterar recursos, com padrões seguros e uma maneira de executar tarefas em um pipeline sem que uma pessoa precise fazer login.

## O que você precisa saber

### Ferramentas para acesso programático

| Ferramenta | Uso |
|---|---|
| Console do Google Cloud | Exploração visual e tarefas pontuais |
| `gcloud` | A maioria dos serviços; scripts e trabalho interativo |
| `gcloud storage` | Operações do Cloud Storage (substitui `gsutil` na maioria das tarefas) |
| `bq` | BigQuery |
| `kubectl` | Objetos Kubernetes no GKE |
| Cloud Shell | Um terminal no navegador com as ferramentas instaladas |
| Cloud Shell Editor e Cloud Code | Edição e depuração no navegador ou em uma IDE |
| Bibliotecas de cliente e APIs REST | Código de aplicação |
| Terraform | Infraestrutura declarativa (lição 2.4b) |

### Autenticação

Em uma estação de trabalho, `gcloud auth login` autentica um usuário, e `gcloud auth application-default login` cria as **Application Default Credentials (ADC)** que as bibliotecas usam. No Cloud Shell, você já está autenticado. Em um recurso do Google Cloud, como uma VM ou um serviço do Cloud Run, o código usa a **conta de serviço associada** pelo servidor de metadados, sem arquivos. Fora do Google Cloud, prefira o **Workload Identity Federation** a partir de um provedor de identidade externo, como o GitHub Actions ou um sistema local, em vez de arquivos de chave baixados (lição 4.2b). A **personificação de conta de serviço** permite que uma pessoa ou um sistema atue como uma conta de serviço sem possuir a chave dela:

```bash
gcloud compute instances list --impersonate-service-account=ops-sa@ecom-web-prod-4821.iam.gserviceaccount.com
```

O chamador precisa de `roles/iam.serviceAccountTokenCreator` nessa conta de serviço.

### Configurações, saída e filtros

O gcloud tem uma gramática consistente: `gcloud <serviço> <recurso> <verbo>`, por exemplo `gcloud compute instances list`. As propriedades vêm da configuração ativa ou de flags como `--project`. A saída é controlada por `--format` (table, json, yaml, value, csv) e reduzida com `--filter`, que é executado no cliente depois que os dados são recuperados, além de `--limit` e `--sort-by`.

## Como funciona na prática

Torne impossível confundir o projeto certo. Crie uma configuração por ambiente e mostre-a no prompt:

```bash
gcloud config configurations create prod
gcloud config set project ecom-web-prod-4821
gcloud config set compute/region europe-west4
gcloud config configurations create dev
gcloud config set project ecom-web-dev-4822
gcloud config configurations list
CLOUDSDK_ACTIVE_CONFIG_NAME=prod gcloud compute instances list
```

A variável de ambiente `CLOUDSDK_ACTIVE_CONFIG_NAME` seleciona uma configuração para um único comando, o que é útil em scripts.

Encontre as VMs sem o rótulo `team` e mostre os nomes e as zonas:

```bash
gcloud compute instances list \
  --filter="-labels.team:*" \
  --format="table(name,zone.basename(),status,machineType.basename())"
```

Adicione o rótulo que falta a cada resultado (faça antes uma verificação de simulação, com echo):

```bash
for vm in $(gcloud compute instances list --filter="-labels.team:*" --format="value(name,zone.basename())" | tr '\t' ','); do
  name=${vm%,*}; zone=${vm#*,}
  gcloud compute instances add-labels "$name" --zone="$zone" --labels=team=unassigned
done
```

Desligue todo o ambiente de desenvolvimento à noite usando filtros e um agendador. Por exemplo, os agendamentos de instância podem ser anexados como políticas de recurso:

```bash
gcloud compute resource-policies create instance-schedule nightly-stop \
  --region=europe-west4 --vm-stop-schedule="0 19 * * 1-5" --timezone=Europe/Amsterdam
gcloud compute instances add-resource-policies web-dev-1 --zone=europe-west4-a --resource-policies=nightly-stop
```

Explore a API por trás de um comando com `--log-http`, que imprime as requisições e as respostas e mostra o método REST que o gcloud chama. Use `gcloud help` e `gcloud <comando> --help` para a referência, e `gcloud cheat-sheet` para um resumo.

Execute uma etapa de pipeline sem intervenção humana, usando personificação ou federação, nunca um arquivo de chave no repositório:

```bash
gcloud auth login --cred-file=./wif-config.json   # configuração do Workload Identity Federation
gcloud storage cp build/app.tar.gz gs://retail-releases-prod/
```

### Cloud Shell e Cloud Code

O Cloud Shell tem um pequeno diretório pessoal persistente (5 GB) e um Cloud Shell Editor baseado no Code OSS, além de uma **visualização web** para aplicações que escutam em uma porta. As sessões terminam após um período de inatividade, mas os arquivos no diretório pessoal permanecem. O **Cloud Code** acrescenta suporte ao Google Cloud ao VS Code e às IDEs da JetBrains, com ferramentas para Kubernetes e Cloud Run e emulação local. Existem **emuladores** para Pub/Sub, Firestore, Bigtable e Spanner, para que você possa testar sem recursos na nuvem.

### Criando um script de operações repetível

Um bom script de operações tem as mesmas características, qualquer que seja a ferramenta. Ele informa explicitamente o alvo (`--project`, `--zone`), mostra o que vai fazer antes de fazer, aceita uma execução de teste e para no primeiro erro. Em shell, comece com `set -euo pipefail`, leia o projeto de uma variável e mostre os comandos em uma primeira passagem com echo. Torne as alterações idempotentes: `gcloud compute instances add-labels` pode rodar duas vezes com o mesmo resultado, enquanto um comando de criação falha se o recurso já existe, então verifique antes com um `describe` ou um `list --filter`.

Para a saída, `--format=json` com `jq` é flexível, e `--format="value(name)"` dá um valor por linha para laços. Lembre-se de que as expressões de `--filter` usam campos com pontos e operadores como `:` (contém ou tem), `=`, `~` (expressão regular) e `-` para negação, como em `-labels.team:*` para "sem rótulo team". Quando a listagem é grande, peça apenas os campos de que precisa com projeções de `--format`, porque a API ainda devolve os objetos completos, mas a saída do cliente fica pequena.

Cotas e limites de taxa também se aplicam às chamadas de API. Um script que faz um laço sobre centenas de projetos e chama a mesma API pode atingir a cota de requisições por minuto. Adicione uma pequena pausa ou agrupe as chamadas, e leia a mensagem de erro, que informa a métrica da cota.

### Escolhendo os alvos da automação

Decida cedo onde uma operação deve morar. Uma correção pontual pertence a um script que você revisa e depois descarta. Uma tarefa recorrente, como o desligamento noturno das VMs, pertence a um agendamento gerenciado, como o agendamento de instância acima, o Cloud Scheduler ou um job do Cloud Run, e não ao crontab do notebook de alguém. Uma alteração em uma infraestrutura de longa duração pertence ao Terraform, para que o próximo apply não a desfaça. Misturar essas formas, por exemplo editar com um script uma VM gerenciada pelo Terraform, é como começa o drift.

## Armadilhas comuns

- **Rodar scripts na configuração que estiver ativa por acaso.** Defina `--project` explicitamente nos scripts ou use configurações nomeadas.
- **Usar `--filter` e esperar uma filtragem no servidor.** Ele roda depois que os dados voltam, então listagens muito grandes continuam lentas.
- **Guardar credenciais de usuário em máquinas de build compartilhadas.** Use contas de serviço associadas ou federação.
- **Criar arquivos de chave de conta de serviço por conveniência.** A personificação e a federação evitam segredos de longa duração.
- **Tratar o Cloud Shell como um servidor.** Ele é uma computação temporária, por usuário, com persistência limitada.
- **Colar comandos sem ler as flags.** Um `--zone` ausente pede uma confirmação ou escolhe padrões que você não pretendia.

## Foco do exame

- Escolha a ferramenta certa para uma tarefa interativa, de script ou de aplicação.
- Selecione um método de autenticação para cada ambiente: usuário, conta de serviço associada, federação ou personificação.
- Crie e troque configurações do gcloud com segurança.
- Use `--format` e `--filter` para responder perguntas operacionais.
- Saiba o que o Cloud Shell e o Cloud Code oferecem.

## Resumo

- Use o gcloud, o `gcloud storage`, o `bq` e o `kubectl` para trabalho automatizado, e o console para explorar.
- Autentique com contas de serviço associadas no Google Cloud e com federação fora dele.
- As configurações mantêm conta, projeto e região juntos e evitam erros de projeto.
- `--format`, `--filter` e `--log-http` tornam o gcloud automatizável e transparente.
- O Cloud Shell e o Cloud Code levam as ferramentas para o navegador e para a IDE.
- Evite arquivos de chave; use personificação ou federação.
