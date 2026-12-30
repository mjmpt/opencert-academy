---
id: oci-l-3.2b
exam: oracle-1z0-1072-26
lang: pt-br
title: "Segurança no Object Storage, versionamento, gerenciamento de ciclo de vida, regras de retenção e replicação"
summary: "Proteja buckets na OCI com Pre-Authenticated Requests e chaves do Vault, blinde objetos com versionamento e regras de retenção WORM, automatize limpeza com políticas de ciclo de vida e replique entre regiões."
---

:::brief Chamado de governança: uploads de auditor externo, proteção contra ransomware e buckets de DR
Uma equipe de serviços financeiros armazena demonstrativos trimestrais de auditoria no OCI Object Storage. Um auditor externo sem conta no OCI IAM precisa de acesso temporário de leitura a um prefixo específico por 72 horas. A conformidade exige retenção imutável de sete anos que nem mesmo um administrador da tenancy consiga encurtar ou excluir. A engenharia também precisa de proteção contra sobrescritas acidentais, remoção automática de partes multiparte abandonadas após 7 dias e uma cópia contínua dos demonstrativos enviados em uma região remota da OCI.
:::

## Visibilidade do bucket, criptografia e Pre-Authenticated Requests

Todo bucket recém-criado no OCI Object Storage é **privado** (`NoPublicAccess`) por padrão, exigindo que chamadores se autentiquem via políticas do OCI IAM ou uma **Pre-Authenticated Request (PAR)** válida. Você pode definir acesso público de leitura (`ObjectRead` ou `ObjectReadWithoutList`) para ativos públicos estáticos, embora buckets com dados sensíveis devam permanecer privados.

Todos os objetos são criptografados em repouso por padrão usando **AES-256** e **chaves gerenciadas pela Oracle**, com TLS em trânsito. Para controle de chaves pelo cliente, anexe uma **chave mestra de criptografia gerenciada pelo cliente** do **OCI Vault** (`--kms-key-id`).

Quando um parceiro externo sem credenciais no OCI IAM precisa de acesso temporário, crie uma **Pre-Authenticated Request (PAR)**:

- **Escopo do alvo**: Aplique o escopo a um bucket inteiro, a um **prefixo** de nome de objeto ou a um único **objeto**.
- **Escopo de permissão**: Conceda somente leitura (`ObjectRead`), somente gravação (`ObjectWrite`) ou leitura/gravação (`ObjectReadWrite`), além de listagem de prefixo/bucket (`AnyObjectRead`, `AnyObjectWrite`, `AnyObjectReadWrite`).
- **Expiração obrigatória e revogação**: Toda PAR exige um timestamp de expiração e exibe sua URL secreta apenas na criação. Exclua uma PAR antecipadamente para revogar o acesso sem afetar os objetos armazenados.

```bash
oci os preauth-request create \
  --namespace-name examplens \
  --bucket-name audit-statements-iad \
  --name auditor-q4-read \
  --access-type AnyObjectRead \
  --object-name q4-2026/ \
  --time-expires 2027-01-02T17:00:00Z
```

:::predict Preveja antes de conferir: um administrador cria uma PAR somente leitura para um parceiro externo e sai da tenancy, e mais tarde um engenheiro exclui o objeto da PAR nas configurações do bucket. O que acontece com os arquivos no bucket?
Os arquivos permanecem completamente intactos no bucket. Excluir uma PAR apenas revoga a URL de acesso temporário para que qualquer requisição HTTP futura usando essa URL receba erro de autenticação.
:::

## Versionamento de objetos contra sobrescritas e exclusões acidentais

Habilitar o **Object Versioning** em um bucket preserva versões anteriores de cada objeto sempre que um objeto é sobrescrito ou excluído. Sem versionamento, enviar um novo objeto com a mesma chave substitui permanentemente os bytes antigos, e excluir um objeto o remove imediatamente.

Quando o versionamento está habilitado:

- Cada gravação atribui um **ID de versão** único e marca o upload mais recente como a versão **latest**, retendo versões mais antigas como **versões anteriores**.
- Excluir um objeto sem especificar um ID de versão insere um **marcador de exclusão (delete marker)**, ocultando o objeto de requisições GET/list padrão enquanto deixa todas as versões históricas recuperáveis.
- Listar ou restaurar uma versão mais antiga exige especificar seu ID de versão (ou excluir o marcador de exclusão).
- Versões anteriores consomem cobranças integrais de armazenamento até serem excluídas permanentemente por ID de versão ou limpas por uma regra de Object Lifecycle Management.

O versionamento funciona de forma independente das regras de retenção e protege contra erro humano ou bugs de software, embora um administrador com permissão `OBJECT_DELETE` em objetos versionados ainda possa expurgar IDs de versão específicos, a menos que uma **Retention Rule** bloqueie modificação e exclusão.

## Regras de Object Lifecycle Management

O **Object Lifecycle Management (OLM)** automatiza transições de tier e expiração de objetos usando regras no nível do bucket avaliadas de forma assíncrona. Uma política de ciclo de vida pode conter várias regras filtradas por **prefixo de nome de objeto**, **padrão de nome de objeto**, **versões anteriores** e **uploads multiparte não confirmados**.

Ações comuns de regras do OLM incluem:

- **Mover para Infrequent Access** após N dias desde a criação ou última modificação.
- **Mover para Archive** após N dias para armazenamento frio.
- **Excluir** objetos atuais, **versões anteriores** ou **uploads multiparte não confirmados** (`ABORT`) após N dias.

Alinhe os limites de idade de ciclo de vida com os mínimos dos tiers (31 dias para Infrequent Access, 90 dias para Archive) para que as regras não excluam objetos cedo demais e disparem cobranças de exclusão antecipada.

```bash
oci os object-lifecycle-policy put \
  --namespace-name examplens \
  --bucket-name audit-statements-iad \
  --items '[
    {
      "name": "abort-stale-multiparts",
      "action": "ABORT",
      "timeAmount": 7,
      "timeUnit": "DAYS",
      "target": "multipart-uploads",
      "isEnabled": true
    },
    {
      "name": "archive-after-90d",
      "action": "ARCHIVE",
      "timeAmount": 90,
      "timeUnit": "DAYS",
      "target": "objects",
      "isEnabled": true
    }
  ]'
```

## Regras de retenção para armazenamento imutável de conformidade (WORM)

Diferentemente do versionamento (que permite que usuários autorizados excluam IDs de versão) ou das políticas de ciclo de vida (que excluem objetos automaticamente), as **Retention Rules** impõem imutabilidade Write-Once-Read-Many (**WORM**) para que nem usuários, nem administradores, nem políticas de ciclo de vida consigam modificar ou excluir objetos protegidos antes que a regra permita.

A OCI suporta dois modos de regra de retenção no nível do bucket:

1. **Regra de retenção com prazo definido (Time-bound)**: Protege cada objeto no bucket por uma duração configurada (em dias ou anos) medida a partir do **timestamp de última modificação** de cada objeto. Quando a duração expira para um objeto específico, esse objeto pode ser modificado ou excluído.
2. **Regra de retenção indefinida (Indefinite)**: Protege cada objeto no bucket indefinidamente até que a própria regra seja excluída (desde que a regra não tenha sido bloqueada permanentemente).

Comportamento crítico de governança:

- **Bloqueando uma regra de retenção**: Criar uma regra de retenção inicia a regra em um estado modificável. Você pode **bloquear (lock)** uma regra de retenção com prazo definido ou indefinida para que ela se torne **irreversível**. Após um **atraso de 14 dias** a partir da definição do horário de bloqueio (permitindo verificação antes da irreversibilidade), **ninguém, incluindo administradores da tenancy e Suporte da Oracle, pode excluir a regra ou encurtar o período de retenção**. Você ainda pode estender a duração de uma regra com prazo definido já bloqueada.
- **Interação com versionamento**: Regras de retenção bloqueiam a sobrescrita de um objeto, portanto o versionamento não pode ser habilitado junto com regras de retenção ativas no mesmo bucket em certas configurações conflitantes; verifique sempre a compatibilidade no seu desenho de conformidade (regras de retenção protegem objetos individuais diretamente sem sobrescritas).

| Mecanismo de controle | Problema principal resolvido | Um admin da tenancy pode excluir objetos protegidos antes do prazo? | Suporta movimentação automática de tier? |
|---|---|---|---|
| Pre-Authenticated Request (PAR) | Acesso externo temporário sem chaves | Não aplicável (apenas token de acesso) | Não |
| Object Versioning | Recuperação de sobrescritas e exclusões acidentais | Sim (se tiver permissão para excluir por ID de versão) | Não (combinado com OLM para expirar versões antigas) |
| Object Lifecycle Management | Otimização de custo e expiração agendada | Sim (regras podem ser editadas ou removidas) | Sim (Standard -> IA -> Archive -> Delete) |
| Locked Retention Rule | Imutabilidade regulatória WORM | Não (irreversível após a janela de bloqueio de 14 dias) | Não |

## Replicação do Object Storage entre regiões

A **Object Storage Replication** replica objetos de forma assíncrona de um bucket de origem para um bucket de destino em outra região (ou na mesma região). Você configura uma **política de replicação** no bucket de origem apontando para um bucket de destino existente.

Comportamentos-chave da replicação para conhecer no desenho de arquitetura:

- **O bucket de destino torna-se somente leitura**: Enquanto uma política de replicação aponta para um bucket de destino, clientes não podem gravar diretamente no bucket de destino; apenas o processo de replicação grava lá.
- **Assíncrona e contínua**: Novos uploads, atualizações e exclusões de objetos feitos após a criação da política replicam de forma assíncrona. Objetos existentes enviados *antes* da criação da política **não** são preenchidos retroativamente de forma automática; copie objetos pré-existentes manualmente se necessário.
- **Regra de origem única e sem encadeamento**: Um bucket de origem pode replicar para apenas um bucket de destino por vez, e um bucket de destino não pode encaminhar objetos adiante para um terceiro bucket (sem replicação em cascata).
- **Comportamento de versionamento e tier de armazenamento**: Objetos replicam de forma assíncrona preservando dados e metadados do objeto, e buckets de destino não podem receber gravações conflitantes.

```bash
oci os replication create-replication-policy \
  --namespace-name examplens \
  --bucket-name audit-statements-iad \
  --name iad-to-phx-dr \
  --destination-region us-phoenix-1 \
  --destination-bucket audit-statements-phx
```

## Laboratório de decisão: selecionando controles de governança do Object Storage

Percorra a árvore de decisão do cenário abaixo para associar cada requisito ao controle correto do Object Storage.

```oca-lab
{
  "id": "oci-l-3-2b-os-governance-branch",
  "type": "branch",
  "title": "Selecionar o controle correto do Object Storage",
  "prompt": "Percorra dois chamados de governança no bucket audit-statements-iad e escolha o recurso da OCI que atende a cada requisito.",
  "trademark": "Exercício local ilustrativo de OCI baseado na documentação da Oracle Cloud Infrastructure. Oracle e Oracle Cloud Infrastructure são marcas comerciais ou marcas registradas da Oracle e/ou de suas afiliadas. A OpenCert Academy não é afiliada nem endossada pela Oracle.",
  "start": "q1",
  "nodes": {
    "q1": {
      "prompt": "Chamado 1: Um auditor externo sem usuário no OCI IAM precisa de acesso somente leitura ao prefixo q4-2026/ por 72 horas. Qual controle atende?",
      "choices": [
        {
          "label": "Criar uma PAR com escopo no prefixo q4-2026/, permissão AnyObjectRead e expiração de 72 horas",
          "next": "q2",
          "verdict": "best",
          "outcome": "Acesso temporário com escopo definido sem contas IAM",
          "explain": "Uma PAR com escopo de prefixo concede acesso temporário de leitura sem usuários IAM nem exposição pública do bucket."
        },
        {
          "label": "Alterar public-access-type do bucket para ObjectRead por 72 horas",
          "verdict": "avoid",
          "outcome": "Expõe o bucket inteiro publicamente",
          "explain": "O acesso público ao bucket expõe todos os prefixos na internet em vez de limitar o escopo a um parceiro."
        },
        {
          "label": "Criar uma Retention Rule de 72 horas no bucket",
          "verdict": "avoid",
          "outcome": "Recurso incorreto",
          "explain": "Regras de retenção bloqueiam exclusão e modificação; elas não concedem acesso externo de leitura."
        }
      ]
    },
    "q2": {
      "prompt": "Chamado 2: A conformidade exige imutabilidade WORM por 7 anos mesmo contra administradores da tenancy, além da replicação de objetos existentes e novos para Phoenix. O que atende a ambos?",
      "choices": [
        {
          "label": "Habilitar uma Retention Rule bloqueada com prazo de 7 anos, criar uma política de replicação para Phoenix e copiar objetos existentes separadamente",
          "verdict": "best",
          "outcome": "Conformidade WORM imutável mais cópia completa de DR",
          "explain": "Uma Retention Rule bloqueada impõe proteção WORM irreversível após 14 dias, e a cópia manual cobre objetos anteriores à política."
        },
        {
          "label": "Habilitar Object Versioning, uma regra de ciclo de vida de 7 anos e uma política de replicação",
          "verdict": "avoid",
          "outcome": "Administradores ainda podem excluir versões e objetos pré-existentes ficam de fora",
          "explain": "O versionamento não bloqueia exclusões de versão por administradores, e a replicação não preenche objetos pré-existentes retroativamente."
        },
        {
          "label": "Criar uma política de replicação e aguardar a sincronização automática dos objetos existentes",
          "verdict": "avoid",
          "outcome": "Objetos pré-existentes não são replicados",
          "explain": "A replicação do Object Storage aplica-se apenas a gravações e exclusões executadas após a criação da política."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns de segurança e governança no Object Storage
- **Esperar que a replicação de objetos preencha objetos antigos retroativamente**: A replicação começa a partir do momento em que a política é criada. Copie objetos antigos usando `oci os object bulk-copy` ou scripts personalizados.
- **Gravar em um bucket de destino de replicação**: Buckets de destino tornam-se somente leitura enquanto são alvo de uma política de replicação.
- **Assumir que o Object Versioning impede exclusão por administradores**: Qualquer entidade principal com permissão para excluir IDs de versão específicos pode expurgar o histórico, a menos que uma Retention Rule bloqueada proteja o bucket.
- **Bloquear uma Retention Rule sem testar**: Após a passagem da janela de bloqueio de 14 dias, regras bloqueadas não podem ser excluídas ou encurtadas nem mesmo pelo Suporte da Oracle.
:::

:::exam-lens Mapeando requisitos de governança na 1Z0-1072-26
Lembre estas distinções diretas para questões de `oci-3.2`:
- **Acesso externo sem credenciais IAM** -> Pre-Authenticated Request (PAR) com escopo de objeto/prefixo/bucket e expiração obrigatória.
- **Limpeza automática de uploads multiparte com falha ou versões antigas** -> Object Lifecycle Management (`ABORT` para uploads multiparte, `DELETE` ou `ARCHIVE` para objetos/versões).
- **Imutabilidade WORM bloqueando até administradores da tenancy** -> Retention Rule bloqueada (com prazo definido ou indefinida; atraso de 14 dias antes do bloqueio permanente).
- **Cópia assíncrona multi-região de bucket** -> Política de replicação (destino somente leitura, sem encadeamento, apenas novos objetos).
:::
