---
id: ghactions-l-037
exam: github-actions
objective_ids:
- gha-secure-5
lang: pt-br
title: Federar uma identidade de implantação com OIDC
summary: Substitua uma credencial de nuvem armazenada por um token de curta duração, emitido após uma identidade restrita do GitHub Actions ser
  considerada confiável.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/secure-your-work/security-harden-deployments/oidc-in-cloud-providers
  title: Configuring OpenID Connect in cloud providers (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - without having to store any credentials as long-lived GitHub secrets
  - 'id-token: write'
- url: https://docs.github.com/en/actions/reference/security/oidc
  title: OpenID Connect reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Defines the subject claim that is to be validated by the cloud provider
  - This setting only enables fetching and setting the OIDC token
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Cenário
Uma empresa de mídia implanta uma imagem de contêiner de sua branch `release` em uma conta de produção na nuvem. Atualmente, o fluxo de trabalho lê uma chave de acesso estática à nuvem dos secrets do repositório, e a equipe de plataforma precisa rotacioná-la após cada transição de contratados. A revisão de segurança solicita autenticação federada que confie apenas no repositório e no contexto de implantação pretendidos.
:::

## O que você precisa saber

### Troca de identidade em vez de uma chave armazenada

O OpenID Connect (OIDC) permite que um fluxo de trabalho solicite um token de identidade assinado ao GitHub e o apresente a um provedor de identidade externo. O lado da nuvem valida o token e, quando as condições de confiança correspondem, emite um token de acesso à nuvem de curta duração. O fluxo de trabalho usa esse token de acesso para a implantação. Isso elimina a necessidade de manter uma credencial de nuvem de longa duração nos secrets do GitHub, mas não elimina a necessidade de autorizar cuidadosamente o fluxo de trabalho.

A troca envolve duas decisões de confiança. O GitHub emite um token para uma execução específica do fluxo de trabalho. O provedor de nuvem decide se o emissor, o público e o assunto do token, ou outras declarações, atendem à política configurada. Trate a política da nuvem como o limite efetivo. Uma permissão do fluxo de trabalho que permite solicitar um token não concede, por si só, permissão para modificar um recurso na nuvem.

### Permissão do fluxo de trabalho e confiança do provedor

O fluxo de trabalho ou o trabalho que solicita um token OIDC precisa de `id-token: write`. Essa permissão permite que o trabalho solicite o token. Ela não é uma permissão geral de gravação na nuvem e não altera as permissões do repositório `GITHUB_TOKEN`. Defina as outras permissões separadamente, usando o conjunto mínimo necessário para o trabalho. Uma implantação que faz checkout do código-fonte também pode precisar de `contents: read`.

O provedor de nuvem deve ser configurado para confiar no emissor OIDC do GitHub e emitir credenciais apenas quando as condições das declarações corresponderem. É necessário pelo menos uma condição para impedir que repositórios não confiáveis obtenham acesso. Um assunto pode identificar um repositório e uma branch, ou um ambiente protegido, dependendo do projeto do fluxo de trabalho e das condições aceitas pelo provedor. Um curinga amplo pode incluir acidentalmente forks ou branches sem relação. Corresponda às declarações que representam o limite de implantação pretendido e teste os casos permitidos e negados.

As declarações e os formatos de assunto podem mudar à medida que o GitHub evolui. A referência atual de OIDC documenta declarações padrão, como `iss`, `aud` e `sub`, e menciona novos formatos de assunto imutáveis para alguns repositórios. Copiar uma string de assunto antiga para uma nova política de confiança sem verificar o formato real do repositório pode fazer uma implantação válida falhar. Por outro lado, uma condição ampla demais pode autorizar silenciosamente mais fluxos de trabalho do que o pretendido. Use a referência atual e o guia de configuração específico do provedor de nuvem em uso.

### Ambientes e fluxos de trabalho reutilizáveis

Um ambiente do GitHub pode adicionar restrições de branch ou tag e regras de aprovação a uma implantação. Se a política de confiança da nuvem depender de uma declaração de ambiente, o fluxo de trabalho deverá referenciar esse ambiente, e suas regras de proteção deverão corresponder ao processo de alteração. A aprovação do ambiente e a confiança OIDC são controles separados: um determina se um trabalho de implantação prossegue no GitHub, enquanto o outro determina se o provedor externo aceita o token de identidade.

Fluxos de trabalho reutilizáveis podem centralizar a lógica de implantação, mas a permissão do token deve ser concedida no contexto apropriado do chamador ou do trabalho. Fluxos de trabalho reutilizáveis externos têm considerações adicionais sobre permissões, documentadas pelo GitHub. Mantenha as condições de confiança alinhadas à identidade real do fluxo de trabalho, incluindo os detalhes do fluxo reutilizável quando forem relevantes. Um fluxo de trabalho de implantação não deve obter acesso à produção apenas porque outro fluxo usa o mesmo arquivo reutilizável.

### Compare as opções de credenciais

| Método | Duração e tratamento da credencial | Principal controle a revisar |
|---|---|---|
| Chave de nuvem de longa duração em um secret | Armazenada até ser rotacionada ou revogada | Acesso ao secret, rotação e exposição acidental |
| Token OIDC trocado por acesso à nuvem | O token de identidade e a credencial trocada ficam vinculados à execução ou têm curta duração, conforme o comportamento do provedor | Condições das declarações, público, escopo e permissões da função na nuvem |
| Conta de serviço compartilhada e ampla | Frequentemente reutilizada entre repositórios ou trabalhos | Grande raio de impacto e limites de responsabilidade difíceis de definir |

O OIDC não torna automaticamente uma função na nuvem compatível com o princípio do menor privilégio. A função do provedor ainda precisa de permissões restritas para a implantação real. Mesmo um token com curta duração pode causar danos enquanto estiver válido se sua função puder alterar recursos sem relação com a tarefa.

O OIDC elimina a necessidade de manter uma chave de nuvem de longa duração no GitHub, mas não elimina a necessidade de projetar a autorização. O GitHub emite um token de identidade assinado para um trabalho do fluxo de trabalho, e o provedor de nuvem verifica suas declarações de acordo com uma configuração de confiança antes de conceder acesso à nuvem. Configure essa confiança para identificar o repositório pretendido e, quando apropriado, a branch, o ambiente ou o fluxo de trabalho reutilizável. Evite uma regra que aceite todos os repositórios de uma organização quando a intenção for permitir apenas um projeto de implantação. O fluxo de trabalho também precisa da permissão para solicitar um token de ID, e o trabalho deve receber a menor função na nuvem que permita realizar sua tarefa. Inspecione as declarações do token esperadas pelo provedor e confirme que o assunto do fluxo de trabalho corresponde a elas. Em produção, associe o trabalho a um ambiente protegido e mantenha a política do provedor alinhada ao mesmo limite de implantação. Uma troca de token bem-sucedida comprova que as condições de identidade corresponderam; por si só, não comprova que as permissões do trabalho na nuvem estão restritas ao escopo mínimo.

## Como funciona na prática

Primeiro, a equipe de plataforma cria uma entrada de provedor de identidade na nuvem para o emissor do GitHub e, em seguida, cria uma função cuja política de confiança corresponde ao repositório e ao contexto da versão. A sintaxe varia entre provedores, portanto, não copie exemplos de AWS, Azure ou Google de um para outro. O fluxo de trabalho solicita um token OIDC, e uma ação de login do provedor o troca por credenciais de nuvem. O trecho a seguir mostra o formato da permissão no lado do GitHub; a ação do provedor e suas entradas devem seguir o guia oficial desse provedor.

```yaml
name: deploy
on:
  push:
    branches: [release]
permissions:
  contents: read
jobs:
  production:
    environment: production
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@FULL_COMMIT_SHA
      - name: Exchange GitHub identity for cloud access
        uses: PROVIDER/OIDC-ACTION@FULL_COMMIT_SHA
```

As referências a espaços reservados são intencionais: selecione e verifique a ação mantida pelo provedor e fixe sua versão conforme a política de segurança de ações. Configure a política de confiança externa para corresponder ao repositório pretendido e à declaração de versão ou de ambiente. Conceda à função de nuvem resultante apenas as operações de implantação necessárias para esse trabalho. Evite adicionar permissões sem relação com a tarefa no escopo do fluxo de trabalho quando apenas um trabalho precisa de OIDC.

Para a implantação gradual, teste uma execução no contexto de versão permitido e verifique se o registro de auditoria do provedor mostra o assunto e a função esperados. Em seguida, teste uma execução de uma branch ou de um repositório não confiável e confirme que o provedor nega a troca. Se a aprovação de ambiente fizer parte do projeto, verifique se o trabalho não consegue obter credenciais de produção antes dessa aprovação. Documente os valores das declarações e o limite da função para que transferências, renomeações de repositórios ou mudanças no formato das declarações acionem uma revisão deliberada.

### Diagnóstico guiado: diferenciar a permissão para solicitar o token da autorização na nuvem

OIDC envolve duas decisões distintas. O job precisa de id-token: write para solicitar um token de identidade do GitHub. Em seguida, o provedor avalia o emissor, o público e o assunto configurados, ou outras claims compatíveis, antes de conceder acesso à nuvem. Se a troca falhar, compare a identidade que o workflow pretende apresentar com a condição de confiança do provedor. Se a troca funcionar, mas a implantação for negada, inspecione separadamente as permissões da função na nuvem. A permissão para solicitar um token não é permissão para recursos da nuvem.

Em produção, mantenha a condição vinculada ao repositório e ao contexto de implantação pretendidos. Se a política do provedor confia em um curinga amplo da organização, embora apenas um repositório de release deva implantar, restrinja-a antes de habilitar o workflow. A proteção do ambiente pode adicionar um limite de aprovação no GitHub, mas não substitui as verificações de confiança do provedor. Registre casos de teste permitidos e negados para que uma alteração posterior na política não amplie silenciosamente o limite de produção.

:::predict Evidência: o job de produção tem id-token: write, mas o provedor de nuvem rejeita o token porque seu assunto identifica o ambiente de release, enquanto a regra de confiança espera um assunto de branch. Adicionar permissão de gravação na nuvem ao GITHUB_TOKEN corrige essa troca?
Não. As permissões de repositório do GITHUB_TOKEN são separadas da confiança OIDC do provedor. Compare as claims de identidade reais do workflow com o assunto esperado pelo provedor e configure os limites pretendidos para o repositório e o ambiente. Mantenha id-token: write somente no job que solicita o token de identidade.
:::

```oca-lab
{
  "id": "gha-037-oidc-trust-boundary",
  "type": "branch",
  "title": "Alinhe as claims OIDC à confiança da nuvem",
  "prompt": "Caso sintético de produção: somente o repositório acme/webapp deve implantar a partir do ambiente de produção protegido. O job precisa de um token de identidade; a regra de confiança do provedor aceita atualmente repo:acme/*:ref:refs/heads/release. Escolha o limite de permissão e depois o limite de confiança do provedor.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Qual permissão do GitHub deve estar no job de implantação que solicita o token de identidade?",
      "choices": [
        {
          "label": "Conceder id-token: write ao job de implantação e manter mínimas as demais permissões.",
          "verdict": "best",
          "outcome": "Isso permite solicitar o token sem transformar a permissão em acesso geral de gravação na nuvem.",
          "explain": "O provedor ainda decide se confia nas claims.",
          "next": "second"
        },
        {
          "label": "Conceder write-all para o job acessar a nuvem.",
          "verdict": "avoid",
          "outcome": "Permissões amplas do repositório não autorizam uma troca de identidade na nuvem e excedem a necessidade declarada.",
          "explain": "A permissão id-token e as permissões da função na nuvem são controles separados."
        }
      ]
    },
    "second": {
      "prompt": "Qual condição de confiança corresponde melhor ao limite de implantação indicado?",
      "choices": [
        {
          "label": "Corresponder às claims do repositório pretendido e do ambiente de produção protegido; depois conceder à função resultante na nuvem somente permissões de implantação.",
          "verdict": "best",
          "outcome": "A condição identifica o repositório e o contexto de implantação que o provedor deve aceitar.",
          "explain": "Teste identidades permitidas e negadas."
        },
        {
          "label": "Manter o curinga amplo de acme porque todos os branches de release são confiáveis.",
          "verdict": "avoid",
          "outcome": "O curinga pode admitir repositórios além de acme/webapp.",
          "explain": "Restrinja a confiança ao repositório e ao ambiente necessários."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Tratar `id-token: write` como autorização na nuvem.** Ela apenas permite solicitar o token do GitHub. A política de confiança e as permissões da função do provedor determinam a autorização.
- **Deixar ampla a condição do provedor.** Uma condição que corresponda a todas as branches ou a todos os repositórios pode autorizar fluxos de trabalho não planejados. Restrinja as declarações de identidade ao limite de implantação.
- **Reutilizar um valor de assunto copiado sem verificá-lo.** Confirme o formato atual das declarações do repositório e a sintaxe de correspondência do provedor.
- **Definir a permissão em um escopo desnecessariamente amplo.** Conceda acesso ao token OIDC ao trabalho de implantação que precisa dele e especifique explicitamente as outras permissões necessárias.
- **Supor que o OIDC substitui o princípio do menor privilégio.** Restrinja a função na nuvem e revise suas permissões independentemente da duração do token.
- **Pular os testes negativos.** Verifique se uma branch, um ambiente ou um repositório não autorizado não consegue trocar o token.
:::

:::exam-lens Foco do exame
- Diferencie a permissão para solicitar um token do GitHub da autorização na nuvem.
- Identifique a função das condições de confiança do provedor nas declarações do token.
- Escolha a federação OIDC quando um fluxo de trabalho precisar de acesso à nuvem sem uma credencial armazenada de longa duração.
- Reconheça que a proteção do ambiente, a confiança na identidade e as permissões da função na nuvem são controles separados.
:::

## Resumo

- O OIDC permite que o GitHub Actions troque a identidade de uma execução por acesso externo de curta duração.
- O fluxo de trabalho solicitante precisa de `id-token: write`, que não concede acesso a recursos na nuvem.
- O provedor de nuvem deve validar o emissor e as condições das declarações antes de emitir credenciais.
- Restrinja tanto a identidade do fluxo de trabalho confiável quanto a função na nuvem resultante.
- Teste uma implantação permitida e uma identidade negada antes de confiar na política.
