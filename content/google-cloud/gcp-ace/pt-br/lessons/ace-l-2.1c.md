---
id: ace-l-2.1c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.1]
lang: pt-br
title: "Cloud Run e Cloud Run functions para cargas sem servidor"
summary: "Implante contêineres e funções no Cloud Run, configure escalonamento, entrada e autenticação e decida entre hospedagem sem servidor, VM ou GKE."
origin: ai-draft
sources:
  - url: https://cloud.google.com/run/docs/deploying
    title: "Deploying to Cloud Run (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud run deploy"]
  - url: https://cloud.google.com/run/docs/configuring/min-instances
    title: "Set minimum instances for services (Google Cloud)"
    checked: 2026-11-23
    expect: ["minimum"]
  - url: https://cloud.google.com/functions/docs/concepts/overview
    title: "Cloud Run functions overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud run functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Uma equipe de marketing precisa de uma pequena API que recebe envios de formulários, os armazena e envia um e-mail de confirmação. O tráfego fica quase zerado durante a noite e cresce depois das campanhas. A equipe não quer manter servidores nem aplicar correções. Um requisito separado: quando um arquivo chega a um bucket, um pequeno trecho de código precisa redimensioná-lo. Você decide como hospedar cada parte e faz a implantação.
:::

## Serviços Cloud Run e arquitetura de funções

### Cloud Run

O **Cloud Run** roda contêineres sem estado e escala de zero até muitas instâncias conforme as requisições chegam, voltando a zero quando fica ocioso. Você fornece uma imagem de contêiner (ou código-fonte que o Google transforma em uma imagem), e o Cloud Run oferece o endpoint HTTPS, os certificados, o autoscaling e o gerenciamento de revisões. Você paga pelos recursos usados enquanto atende requisições ou, se escolher o faturamento por instância, enquanto as instâncias estão em execução.

Propriedades importantes:

- **Services** respondem a requisições HTTP e recebem uma URL estável. **Jobs** rodam até terminar, sem atender requisições, o que serve para tarefas em lote. Os **worker pools** existem para processamento em segundo plano no modelo de pull.
- Uma **revisão** é um instantâneo imutável do código e da configuração. Cada implantação cria uma nova revisão. O tráfego pode ser dividido entre revisões para lançamentos canário, ou revertido de imediato.
- A **concorrência** define quantas requisições uma instância atende ao mesmo tempo. O padrão é 80 requisições por instância, e você pode definir um valor menor para códigos intensivos em CPU.
- **Instâncias mínimas** mantêm um número de instâncias aquecidas para evitar cold starts, com custo. **Instâncias máximas** limitam o escalonamento para proteger os sistemas a jusante e os gastos.
- A **entrada** controla quem pode alcançar o serviço (todos, interno ou interno mais balanceador de carga). A **autenticação** é exigida por padrão, e você concede `roles/run.invoker` aos chamadores. Uma API pública permite acesso sem autenticação, o que significa conceder esse papel a `allUsers`.

### Cloud Run functions

As **Cloud Run functions** (antes Cloud Functions de 2ª geração) permitem implantar uma única função em um idioma compatível e fazê-la rodar em resposta a uma requisição HTTP ou a um evento, como a finalização de um objeto no Cloud Storage ou uma mensagem do Pub/Sub. Por baixo, ela usa o Cloud Run e o Eventarc, então valem as mesmas ideias de revisão, escalonamento e IAM. Use funções para pequenos trechos de código de integração com uma única finalidade, e serviços do Cloud Run para aplicações completas e contêineres personalizados.

### Escolhendo uma plataforma

| Necessidade | Escolha |
|---|---|
| Código de integração de eventos, poucas linhas | Cloud Run functions |
| Contêiner sem estado com HTTP | Serviço do Cloud Run |
| Tarefa em lote que termina | Job do Cloud Run |
| Controle total do Kubernetes, muitos serviços, sidecars | GKE |
| Estado de longa duração, SO personalizado, software licenciado | Compute Engine |

As plataformas sem servidor têm limites: tempo limite de requisição, nenhum disco local persistente e um contêiner que precisa escutar na porta indicada em `PORT`. Qualquer coisa que viole essas regras precisa de uma VM ou do GKE.

## Implantar contêineres serverless

Implante a API de formulários a partir do código-fonte. O Cloud Run cria o contêiner para você:

```bash
gcloud run deploy form-api \
  --source=. \
  --region=europe-west4 \
  --no-allow-unauthenticated \
  --min-instances=0 --max-instances=20 \
  --concurrency=80 \
  --set-env-vars=BUCKET=ecom-forms-dev \
  --service-account=form-api-sa@ecom-web-dev-4822.iam.gserviceaccount.com
```

Como o serviço nega chamadas sem autenticação, dê à conta de serviço do site permissão para invocá-lo:

```bash
gcloud run services add-iam-policy-binding form-api --region=europe-west4 \
  --member="serviceAccount:web-frontend-sa@ecom-web-dev-4822.iam.gserviceaccount.com" \
  --role="roles/run.invoker"
```

Para liberar uma nova versão aos poucos, implante sem tráfego e depois divida:

```bash
gcloud run deploy form-api --source=. --region=europe-west4 --no-traffic --tag=canary
gcloud run services update-traffic form-api --region=europe-west4 --to-revisions=LATEST=10
```

Se o canário se comportar mal, envie todo o tráfego de volta para a revisão anterior:

```bash
gcloud run services update-traffic form-api --region=europe-west4 --to-revisions=form-api-00007-abc=100
```

Implante a função de redimensionamento, acionada quando um arquivo é finalizado em um bucket:

```bash
gcloud functions deploy resize-image \
  --gen2 --runtime=python312 --region=europe-west4 \
  --source=. --entry-point=resize \
  --trigger-event-filters="type=google.cloud.storage.object.v1.finalized" \
  --trigger-event-filters="bucket=ecom-uploads-dev" \
  --service-account=resize-sa@ecom-web-dev-4822.iam.gserviceaccount.com
```

A conta de serviço precisa de permissão para ler do bucket e gravar os resultados. Para uma tarefa em lote que roda uma vez por noite, use um job do Cloud Run e acione-o com o Cloud Scheduler:

```bash
gcloud run jobs create nightly-report --image=europe-west4-docker.pkg.dev/ecom-web-dev-4822/apps/report:1.0 --region=europe-west4
gcloud scheduler jobs create http nightly-report-trigger --schedule="0 2 * * *" --location=europe-west4 \
  --uri="https://run.googleapis.com/v2/projects/ecom-web-dev-4822/locations/europe-west4/jobs/nightly-report:run" \
  --http-method=POST --oauth-service-account-email=scheduler-sa@ecom-web-dev-4822.iam.gserviceaccount.com
```

No Terraform, um serviço é um recurso `google_cloud_run_v2_service` com um bloco `template` que guarda a imagem, o escalonamento e a conta de serviço.

### Cold starts

Um serviço com escala até zero tem um atraso na primeira requisição após um período ocioso, quando uma instância precisa iniciar. Defina `--min-instances=1` para serviços voltados ao usuário e sensíveis à latência, aceite o custo extra e mantenha pequeno o trabalho de inicialização do contêiner.

### Segredos, rede e gatilhos

Não coloque senhas em variáveis de ambiente no controle de código-fonte. O Cloud Run pode montar valores do **Secret Manager** como variáveis de ambiente ou arquivos, e a conta de serviço precisa de `roles/secretmanager.secretAccessor` apenas nesses segredos:

```bash
gcloud run services update form-api --region=europe-west4 \
  --set-secrets=SMTP_PASSWORD=smtp-password:latest
```

Por padrão, um serviço do Cloud Run alcança a internet, mas não a sua VPC. Para chamar um banco de dados privado ou um serviço interno, conecte o **Direct VPC egress** ou um **conector Serverless VPC Access** e escolha quais tráfegos passam pela VPC (apenas faixas privadas, ou todos). A entrada é uma configuração separada: `internal` permite apenas chamadores dentro da VPC do projeto e de alguns serviços do Google, e `internal-and-cloud-load-balancing` é a configuração a usar atrás de um balanceador de carga externo.

Para projetos orientados a eventos, há três gatilhos comuns. O **Eventarc** encaminha eventos de serviços do Google (a finalização de um objeto no Cloud Storage, uma entrada de log de auditoria) para uma função ou serviço. As **assinaturas push do Pub/Sub** entregam mensagens a um endpoint HTTPS, que o Cloud Run pode receber com um token OIDC que comprova quem enviou. O **Cloud Scheduler** chama uma URL ou inicia um job em um cronograma cron. Qualquer que seja o usado, a identidade chamadora precisa do papel de invoker no destino, que é a causa mais comum de erro 403 em uma configuração nova.

Por fim, lembre que o modo sem servidor não elimina a necessidade de projetar para falhas. Eventos podem ser entregues mais de uma vez, então os manipuladores devem ser **idempotentes**: processar o mesmo arquivo duas vezes deve dar o mesmo resultado, e não duas cobranças ou dois e-mails. Retorne um status de falha para erros que você quer que sejam reenviados, e um status de sucesso para mensagens que você quer descartar.

## Pontos de atenção operacionais

- **Permitir acesso sem autenticação por padrão.** Comece privado e adicione `allUsers` apenas em serviços intencionalmente públicos.
- **Gravar no disco local e esperar que ele persista.** As instâncias são efêmeras. Guarde os dados no Cloud Storage ou em um banco de dados.
- **Não definir máximo de instâncias.** Um pico de tráfego pode sobrecarregar um banco de dados com limite de conexões. Limite as instâncias.
- **Usar funções para aplicações grandes.** Migre para um serviço do Cloud Run quando elas crescerem.
- **Usar a conta de serviço padrão.** Dê a cada serviço a sua própria conta, com papéis restritos.
- **Esquecer que o contêiner precisa escutar em `PORT`.** O Cloud Run injeta o número da porta, normalmente 8080.

:::warning As instâncias do Cloud Run não mantêm estado e são efêmeras
Qualquer arquivo gravado no sistema de arquivos local de um contêiner do Cloud Run desaparece quando a instância escala até zero ou reinicia. Armazene arquivos enviados no **Cloud Storage**, o estado estruturado no **Cloud SQL** ou no **Firestore**, e tokens de sessão em serviços de cache gerenciados.
:::

:::predict Um receptor interno de webhooks passa de zero solicitações à noite para 400 solicitações simultâneas durante o horário comercial. Como reduzir a latência de cold start no Cloud Run sem manter VMs ociosas 24 horas por dia?
Defina `min-instances` como `1` nos caminhos de pico (ou mantenha `0` para handlers assíncronos sem urgência) e configure a **concurrency** para que um contêiner aquecido processe várias solicitações HTTP simultâneas com eficiência.
:::

:::exam-lens O que o exame testa
- Escolha entre Cloud Run, Cloud Run functions, GKE e Compute Engine a partir das características da carga.
- Implante um serviço a partir de uma imagem ou do código-fonte, configure o escalonamento e defina se ele é público ou privado.
- Faça lançamentos e rollbacks com revisões e divisão de tráfego.
- Escolha jobs do Cloud Run para trabalhos que terminam, e gatilhos do Scheduler ou do Eventarc para os inícios.
- Conceda `roles/run.invoker` ao chamador correto.
:::
