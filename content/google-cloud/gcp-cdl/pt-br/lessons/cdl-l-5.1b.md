---
id: cdl-l-5.1b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.1]
lang: pt-br
title: "Identidade e operações de segurança: autenticação, autorização, auditoria, IAM e termos de SecOps"
summary: "Como autenticação, autorização e auditoria diferem, como funcionam MFA e verificação em duas etapas, como o IAM concede privilégio mínimo e o significado de postura, inteligência de ameaças e resposta a ameaças em SecOps."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["IAM", "role", "principal"]
  - url: https://cloud.google.com/iam/docs/using-iam-securely
    title: "Use IAM securely (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Audit Logs", "Admin Activity"]
  - url: https://cloud.google.com/learn/what-is-zero-trust
    title: "What is zero trust security? (Google Cloud)"
    checked: 2026-11-24
    expect: ["zero trust"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
  - url: https://docs.cloud.google.com/policy-intelligence/docs/troubleshoot-access
    title: "Troubleshoot IAM permissions (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Policy Troubleshooter", "Access state", "Deny rules"]
  - url: https://cloud.google.com/sql/docs/mysql/audit-logging
    title: "Cloud SQL for MySQL audit logging (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["cloudsql.backupRuns.delete", "Admin activity"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Context-aware access"]
  - url: https://cloud.google.com/sql/docs/postgres/pg-audit
    title: "Audit for PostgreSQL using pgAudit (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["pgaudit.log", "Data Access audit logs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Três achados de auditoria: doze Owners, ex-prestadores e trilha de exclusão ausente
Uma auditoria externa revisa o ambiente Google Cloud de uma empresa de software e aponta três problemas prioritários. Doze engenheiros têm o papel amplo **Owner** em produção "por conveniência". Dois prestadores desligados ainda conseguem entrar. O mais grave: ninguém identificou quem excluiu um backup importante do banco no mês passado. O CISO abre um chamado de correção para os três pilares: **autenticação**, **autorização** e **auditoria**.
:::

## Comparando autenticação, autorização e auditoria

| Pilar de segurança | Pergunta principal | Recurso do Google Cloud |
|---|---|---|
| **Autenticação** | Quem é você? | Login da identidade Google com **MFA / verificação em duas etapas (2SV)** ou chaves de segurança FIDO2 |
| **Autorização** | O que você pode fazer? | Políticas allow/deny do **Cloud IAM** que vinculam principals a papéis em recursos |
| **Auditoria** | O que você realmente fez? | **Cloud Audit Logs**: Admin Activity, Data Access, System Event e Policy Denied |

A **autenticação** confirma a identidade com **autenticação multifator (MFA)**, usando fatores de categorias distintas: algo que a pessoa sabe, possui ou é. O Google chama o processo de **verificação em duas etapas (2SV)**. Para administradores, chaves físicas de segurança oferecem forte proteção contra phishing.

A **autorização** usa **Identity and Access Management (IAM)** com três elementos: um **principal** (usuário, grupo ou service account), um **papel** (conjunto de permissões) e um **recurso** (organização, pasta, projeto, bucket ou tabela). Políticas definidas em níveis superiores da hierarquia são herdadas pelos níveis inferiores.

| Tipo de papel IAM | Exemplos | Recomendação para produção |
|---|---|---|
| **Papéis básicos** | `Owner`, `Editor`, `Viewer` | Escopo amplo. Evite em produção, exceto Owner para acesso break-glass |
| **Papéis predefinidos** | `Cloud SQL Client`, `Storage Object Viewer` | Mantidos pelo Google. São o ponto de partida preferido para privilégio mínimo |
| **Papéis personalizados** | Lista restrita de permissões escolhidas pela equipe | Use quando os papéis predefinidos ainda concederem acesso excessivo |

Conceda papéis a **grupos**, não diretamente a cada pessoa. Revisões trimestrais ficam menores e o desligamento remove direitos herdados nos projetos relevantes.

### Lendo uma decisão de acesso no Policy Troubleshooter

Para o chamado do hospital, comece pelo Policy Troubleshooter. Selecione Manual, informe o principal, o nome completo do recurso e a permissão, depois escolha Check access. As duas capturas oficiais abaixo mostram exemplos de treinamento diferentes do Google. Em cada uma, observe como registrar a decisão e a regra relacionada.

```oca-walkthrough
{
  "id": "cdl-l-5-1b-iam-troubleshooter",
  "mode": "screen",
  "platform": "Google Cloud console: Policy Troubleshooter",
  "title": "Leia uma decisão de acesso do IAM no Policy Troubleshooter",
  "trademark": "O Google forneceu estas capturas, reproduzidas sem alterações conforme as orientações educacionais de uso de imagens. O destaque é renderizado separadamente. Google Cloud é marca comercial de Google LLC.",
  "steps": [
    {
      "label": "Abra Tell me more",
      "img": "/static/course/gcp-cdl/iam-access-state.webp",
      "alt": "Abra Tell me more",
      "hotspots": [
        {
          "x": 78.68217054,
          "y": 58.68544601,
          "w": 12.1124031,
          "h": 15.02347418
        }
      ],
      "note": "Neste exemplo, o limite de acesso do principal proíbe o acesso. A avaliação Deny em verde mostra que as políticas de negação não bloquearam a solicitação. O resultado final ainda diz Cannot access."
    },
    {
      "label": "Abra See deny rule na primeira linha",
      "img": "/static/course/gcp-cdl/iam-deny-rules.webp",
      "alt": "Abra See deny rule na primeira linha",
      "hotspots": [
        {
          "x": 81.96125908,
          "y": 48.97435897,
          "w": 12.34866828,
          "h": 6.92307692
        }
      ],
      "note": "Este exemplo separado mostra uma negação explícita na primeira linha. Abra a regra correspondente para verificar o principal e a permissão. Uma linha Unknown indica que faltam evidências para avaliar essa regra."
    }
  ]
}
```

Registre principal, recurso, permissão e horário no chamado. Para investigar o backup, confirme separadamente o evento nos Cloud Audit Logs. No Logs Explorer, filtre pelo método documentado para exclusão de backup do Cloud SQL. Esta consulta é somente leitura:

```text
log_id("cloudaudit.googleapis.com/activity")
protoPayload.methodName="cloudsql.backupRuns.delete"
```

O Google forneceu estas capturas, reproduzidas sem alterações conforme as orientações educacionais de uso de imagens. O destaque é renderizado separadamente. ([Documentação do Google Policy Troubleshooter](https://docs.cloud.google.com/policy-intelligence/docs/troubleshoot-access), [orientações do Google para capturas de tela](https://about.google/brand-resource-center/guidance/)).

## Cloud Audit Logs, zero trust e termos básicos de SecOps

**Cloud Audit Logs** oferece visibilidade de auditoria no Cloud Logging:

- **Admin Activity logs**: alterações de configuração e políticas IAM. Ficam sempre habilitados sem configuração adicional.
- **Data Access logs**: leituras e gravações para serviços e métodos compatíveis. Ficam habilitados por padrão no BigQuery; para a maioria dos outros serviços, é preciso habilitá-los explicitamente.
- **System Event logs**: ações automáticas de manutenção do Google, como migração ao vivo de VMs.
- **Policy Denied logs**: solicitações bloqueadas por regras IAM deny ou Organization Policies.

**Zero trust** usa identidade e contexto nas decisões de acesso. **Identity-Aware Proxy (IAP)** autoriza o acesso às aplicações protegidas e pode aplicar políticas contextuais configuradas.

Três termos de **SecOps** completam o vocabulário de liderança: **postura de segurança** (estado geral de configurações e riscos, acompanhado pelo **Security Command Center**), **inteligência de ameaças** (informações acionáveis sobre TTPs e indicadores de comprometimento, ou IOCs) e **resposta a ameaças** (investigação, contenção, erradicação, recuperação e lições aprendidas de forma coordenada).

## Higiene de IAM por grupos e disciplina de service accounts

Administrar acesso individualmente fica inviável quando a equipe passa de uma dúzia de engenheiros. Conceda papéis do **Cloud IAM** a **grupos** sincronizados com o provedor de identidade corporativo, em vez de endereços de e-mail individuais:

- **Entrada mais rápida**: adicionar uma pessoa a `group:eng-prod-viewers` atribui a base aprovada nos projetos aplicáveis.
- **Mudança de função mais segura**: mover alguém entre equipes troca a participação em grupos e reduz o acúmulo de privilégios em pastas antigas.
- **Desligamento confiável**: desativar a conta corporativa remove login no console, tokens da CLI e permissões herdadas por grupos, depois que as mudanças de identidade e grupos se propagam.
- **Revisão de acesso mais simples**: gestores conferem integrantes dos grupos uma vez por trimestre, em vez de revisar centenas de vínculos IAM dispersos.

**Service accounts** também precisam de controle. Dê a cada aplicação, serviço Cloud Run ou job Dataflow uma service account própria com privilégio mínimo. Evite reutilizar a service account padrão ampla do Compute Engine. Prefira tokens de curta duração com federação de identidade de workload em vez de guardar chaves privadas JSON de longa duração em laptops ou servidores CI.

## Usando Cloud Audit Logs para investigações rápidas

Em incidentes e auditorias, **Cloud Audit Logs** ajuda a substituir suposições por evidências:

- **Admin Activity logs** permanecem habilitados sem configuração adicional e registram criação de VMs, mudanças em políticas IAM, alterações de firewall e exclusões de backups.
- **Data Access logs** cobrem operações de serviço, como leitura de objetos do Cloud Storage, conforme a configuração daquele serviço. Para instruções SQL no Cloud SQL for PostgreSQL, configure pgAudit e habilite a categoria necessária de Data Access. O log administrativo do serviço não lista cada consulta SQL.
- **Policy Denied logs** destacam scripts mal configurados ou possíveis sondagens de movimento lateral que encontram políticas IAM deny ou VPC Service Controls.
- **System Event logs** ajudam a identificar manutenção de infraestrutura feita pelo Google e separar eventos do provedor de mudanças do cliente durante a análise de causa.

Para a exclusão do backup MySQL, filtre o método `cloudsql.backupRuns.delete` em Admin Activity. Para investigar instruções PostgreSQL, use pgAudit e a categoria Data Access adequada. São trilhas diferentes: não trate log administrativo como registro de cada consulta SQL.

## Zero trust com BeyondCorp e Identity-Aware Proxy

Quando o IAP protege a aplicação HTTP do hospital, ele verifica quem pede acesso e avalia a política IAM aplicada à aplicação. Requisitos de dispositivo e localização vêm dos níveis de acesso contextual configurados. Configure aplicação e rede para que as pessoas usem o caminho de acesso previsto, sem presumir que estar na rede interna basta. Revise os grupos e as condições de acesso conforme as funções mudam.

## Transformando métricas de postura em visibilidade executiva

Três medidas mensais ajudam a liderança a acompanhar a higiene IAM: quantidade de vínculos ativos de papéis básicos (`Owner` e `Editor`) em produção, com meta zero fora do break-glass; porcentagem de contas humanas protegidas por 2SV ou chaves de segurança, com meta de 100%; e dias necessários para revogar o acesso de um prestador desligado, com meta zero. Combine as métricas com snapshots trimestrais de postura do **Security Command Center** para mostrar progresso verificável.

Para preparar a resposta a incidentes, pelo menos duas pessoas experientes devem praticar consultas a **Cloud Audit Logs** (Admin Activity, Data Access e Policy Denied) sob pressão de tempo. Responder em cinco minutos "quem alterou este vínculo IAM, de qual IP e quando?" dá evidência útil ao chamado.

Reforce controles técnicos com exercícios de autenticação resistente a phishing e testes de break-glass duas vezes por ano. Quando a equipe usa credenciais de curta duração, papéis predefinidos associados a grupos e auditoria centralizada, as revisões ficam mais claras. Mantenha uma pessoa responsável por cada métrica e um prazo para as ações encontradas.

## Fechando os três achados de auditoria

```text
Achado 1 (12 Owners em produção):
  Remover papéis individuais e vínculos de Owner
  Vincular group:eng-prod-viewers -> roles/cloudsql.viewer
  Vincular group:eng-oncall -> papéis predefinidos restritos de operações do Cloud SQL/Run
  Manter 1 conta Owner de emergência protegida por chaves de segurança FIDO2 + alerta

Achado 2 (ex-contratados ativos):
  Desativar imediatamente as contas de quem saiu; vincular o desligamento do RH à remoção dos grupos
  Exigir verificação em 2 etapas em toda a organização

Achado 3 (sem trilha de exclusão de backup):
  Consultar logs de Admin Activity -> principal, IP e horário encontrados em < 2 minutos
  Habilitar logs de auditoria de Data Access nos bancos de produção + revisão trimestral de acesso
```

A correção remove concessões individuais amplas, coloca visualização do Cloud SQL no grupo apropriado e reserva permissões operacionais mais restritas para o plantão. A conta break-glass é excepcional e monitorada. O processo de desligamento remove as contas externas, e a equipe testa se a consulta do log identifica principal, IP e horário da exclusão.

O [papel Cloud SQL Viewer](https://docs.cloud.google.com/iam/docs/roles-permissions/cloudsql) permite ao grupo consultar a configuração das instâncias. Ele não inclui `cloudsql.instances.connect` nem `cloudsql.instances.login`. Aprove separadamente a conexão, a autenticação no banco e os privilégios SQL.

:::predict Um engenheiro diz: "A autenticação passou com 2SV. Por que o Cloud SQL negou minha solicitação de exclusão?"
A **autenticação** confirmou quem entrou. A **autorização (Cloud IAM)** negou a ação porque o principal não tinha o papel de exclusão necessário, conforme o princípio do **privilégio mínimo**.
:::

:::warning Evite papéis básicos ou vínculos IAM individuais em produção
Conceder `Owner` ou `Editor` diretamente a pessoas cria privilégios órfãos e falhas de auditoria. Vincule papéis **predefinidos ou personalizados** a **grupos**, exija **2SV** e habilite **Data Access logs** nos bancos que precisam desse registro.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-5.1b
Diferencie **autenticação**, **autorização** e **auditoria**. Identifique **principals, papéis IAM (básicos, predefinidos e personalizados) e recursos**, explique **privilégio mínimo** e **zero trust (BeyondCorp / IAP)**, e reconheça os quatro tipos de **Cloud Audit Logs**, além de **postura**, **inteligência de ameaças** e **resposta a ameaças**.
:::
