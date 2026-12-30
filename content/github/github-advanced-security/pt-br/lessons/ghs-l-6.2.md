---
id: ghs-l-6.2
exam: github-advanced-security
lang: pt-br
title: "Configurando default setups, configurações de segurança personalizadas e herança"
summary: "Aplique configurações de segurança recomendadas pelo GitHub e personalizadas, gerencie atribuições padrão para novos repositórios e controle herança e sobreposições de imposição."
---

:::brief Desvio de configuração em 250 repositórios de engenharia
Uma equipe de plataforma corporativa habilitava anteriormente os recursos de segurança manualmente, repositório por repositório. Em seis meses, 40 repositórios recém-criados foram lançados sem Push Protection, 18 repositórios tiveram atualizações de segurança do Dependabot desativadas por mantenedores locais e 12 repositórios que executavam builds C++ personalizados quebraram quando alguém tentou sobrescrever acidentalmente seus workflows avançados de CodeQL. Padronizar em **configurações de segurança do GitHub (security configurations)** com padrões explícitos e regras de herança evita desvios de configuração sem quebrar pipelines personalizados.
:::

## Configurações recomendadas pelo GitHub vs. configurações de segurança personalizadas

Uma **configuração de segurança (security configuration)** é um modelo reutilizável de definições de habilitação abrangendo Supply Chain Security, Code Security e Secret Protection que proprietários da organização ou da empresa anexam a repositórios em massa.

O GitHub disponibiliza dois tipos de configuração em **Organization Settings > Code security > Configurations**:

1. **Configuração recomendada pelo GitHub (GitHub recommended)**: Uma linha de base integrada e não editável mantida pelo GitHub. Ela habilita grafo de dependências, alertas do Dependabot, atualizações de segurança do Dependabot, default setup do CodeQL (suíte padrão `default`), verificação de segredos e Push Protection sem bloquear (`Enforce`) as definições contra alterações no nível do repositório. Use *GitHub recommended* ao integrar repositórios padrão rapidamente sem regras personalizadas de governança.
2. **Configurações de segurança personalizadas (Custom security configurations)**: Modelos editáveis em que administradores especificam alternâncias exatas para cada recurso de segurança, escolhem suítes de consultas (`default` vs. `security-extended`) e modelos de ameaça para o default setup do CodeQL, habilitam **descarte delegado de alertas** ou **contorno delegado**, habilitam detecção genérica/não provedora de segredos e decidem se devem **impor (Enforce)** essas definições.

| Recurso da configuração | GitHub recommended | Configuração de segurança personalizada |
|---|---|---|
| **Alternâncias editáveis** | Não (linha de base gerenciada pelo GitHub) | Sim (controle total por recurso: `Enabled`, `Disabled` ou `Not set`) |
| **Bloqueio por imposição** | Não imposta (admins de repo podem alterar definições locais) | Configurável (`Enforce` trava definições gerenciadas contra alterações de admins de repo) |
| **Escolha da suíte de consultas CodeQL** | Suíte padrão `default` | Selecione `default` ou `security-extended`, além do modelo de ameaça `remote` / `local` |
| **Fluxos delegados** | Usa padrões normais | Configura explicitamente contorno delegado de push e descarte delegado de alertas |
| **Atribuição padrão para novos repos** | Pode ser definida como padrão da org | Pode ser definida como padrão da org separadamente para repos **públicos** e **privados/internos** |

## Definindo padrões e tratando a herança de `"Not set"`

Cada configuração de segurança personalizada permite definir cada capacidade individual em um de três estados:

- **`Enabled`**: Ativa o recurso em todo repositório anexado (para o default setup do CodeQL, configura o default setup salvo quando um advanced setup é preservado conforme sua definição de sobrescrita).
- **`Disabled`**: Desativa o recurso em todo repositório anexado.
- **`Not set`**: Deixa a configuração atual daquele recurso no repositório completamente intacta.

Usar **`Not set`** estrategicamente é essencial em organizações heterogêneas. Suponha que 200 repositórios usem default setup do CodeQL, enquanto 15 repositórios C++ executam configurações avançadas personalizadas em `.github/workflows/codeql.yml`. Se você anexar indiscriminadamente uma configuração imposta com **Code scanning default setup: `Enabled`**, entrará em conflito ou desabilitará workflows avançados dependendo do escopo. Em vez disso, crie duas configurações:

1. **`Tier-1 Standard Apps`** (definida como padrão para novos repos privados/internos): `Enforced`, **Secret Protection: Enabled**, **Push Protection: Enabled**, **Dependabot alerts & security updates: Enabled**, **Code scanning default setup: Enabled (`security-extended`)**.
2. **`Tier-1 Custom Build Apps`** (aplicada explicitamente aos 15 repos C++): `Enforced`, **Secret Protection: Enabled**, **Push Protection: Enabled**, **Dependabot alerts & security updates: Enabled**, **Code scanning default setup: `Not set`** (mantendo intactos os arquivos `.github/workflows/codeql.yml` personalizados enquanto ainda bloqueia Secret Protection e Dependabot).

```json
{
  "name": "Tier-1 Custom Build Apps",
  "description": "Enforces Secret Protection and Dependabot while preserving custom CodeQL workflows",
  "enforcement": "enforced",
  "dependency_graph": "enabled",
  "dependabot_alerts": "enabled",
  "dependabot_security_updates": "enabled",
  "code_scanning_default_setup": "not_set",
  "secret_scanning": "enabled",
  "secret_scanning_push_protection": "enabled",
  "secret_scanning_validity_checks": "enabled"
}
```

:::exam-lens Como `"Not set"` e `"Enforced"` interagem
No GH-500, lembre-se de duas regras sobre configurações **Enforced**:
1. Apenas campos explicitamente definidos como **`Enabled`** ou **`Disabled`** são bloqueados pela imposição; qualquer campo definido como **`Not set`** permanece sob controle do administrador do repositório.
2. Quando você marca uma configuração como o **padrão para repositórios recém-criados** (configurado separadamente para repositórios **públicos** vs. **privados e internos**), todo novo repo herda automaticamente essa configuração no momento da criação, eliminando a lacuna em que um primeiro push ocorre antes de os recursos de segurança serem ativados.
:::

## Aplicando configurações e default setup em escala

Ao habilitar o **default setup** do CodeQL em dezenas ou centenas de repositórios de uma só vez (seja por uma configuração de segurança ou por **Bulk actions** em **Security Overview > Coverage**), o GitHub executa uma verificação automatizada de elegibilidade prévia em cada repositório:

- O GitHub inspeciona as linguagens detectadas no repositório.
- Se um repositório contiver apenas **linguagens sem suporte** ou já usar um workflow CodeQL de **advanced setup**, o GitHub informa por que o default setup não pôde ser aplicado de forma limpa em vez de falhar builds silenciosamente.
- Onde for elegível, o GitHub provisiona o default setup com a suíte de consultas escolhida (`default` ou `security-extended`) e o modelo de ameaça (`remote` ou `remote, local`), enfileirando imediatamente as varreduras iniciais de linha de base.

Você também pode inspecionar e criar configurações personalizadas programaticamente via GitHub REST API antes de implantá-las entre unidades de negócio:

```bash
# Create an organization custom security configuration via GitHub CLI
gh api -X POST /orgs/acme-org/code-security/configurations \
  -f name="Tier-1 Standard Apps" \
  -f description="Enforced Secret Protection, Dependabot, and CodeQL default setup" \
  -f dependency_graph="enabled" \
  -f dependabot_alerts="enabled" \
  -f dependabot_security_updates="enabled" \
  -f code_scanning_default_setup="enabled" \
  -f secret_scanning="enabled" \
  -f secret_scanning_push_protection="enabled" \
  -f secret_scanning_validity_checks="enabled" \
  -f enforcement="enforced"
```

Ao implantar o default setup em escala a partir de **Security Overview > Coverage**, filtre os repositórios primeiro por cobertura de linguagens, status ativo ou visibilidade. Excluir repositórios arquivados e repositórios com linguagens sem suporte mantém seus diagnósticos de implantação focados em falhas de build acionáveis em vez de avisos ruidosos de elegibilidade.

## Resolvendo conflitos com workflows avançados existentes

Uma dúvida frequente de implantação é o que acontece quando uma organização habilita o **Code scanning default setup** por meio de uma configuração de segurança em um repositório que já executa um workflow personalizado `.github/workflows/codeql.yml`. Por design, um repositório não pode executar o default setup do CodeQL e um workflow avançado do CodeQL simultaneamente porque os dois mecanismos disputariam o mesmo armazenamento de alertas CodeQL.

Ao aplicar uma configuração que define `code_scanning_default_setup` como `enabled`, o GitHub verifica se existem configurações de advanced setup. A menos que um administrador opte explicitamente por sobrescrever configurações avançadas (ou desvincule o arquivo de workflow antigo), o GitHub preserva workflows personalizados ou pula repositórios conflitantes e relata o status de conflito no resumo da implantação. Para organizações que mantêm uma mistura de microsserviços padrão e aplicações compiladas especializadas, manter duas configurações personalizadas dedicadas (`Enabled` para aplicações padrão e `Not set` para repos com workflow personalizado) oferece herança previsível sem apagar acidentalmente pipelines C++ ajustados manualmente ou consultas personalizadas.

Você também pode impor **configurações de segurança corporativas (enterprise security configurations)** criadas no nível da empresa e enviadas para as organizações membros. Uma configuração de propriedade da empresa garante que toda organização da companhia parta da mesma linha de base de segurança validada, permitindo que proprietários de organização gerenciem definições locais não impostas ou atribuam configurações específicas da org onde a política corporativa permitir.

:::warning Configurações impostas sobrescrevem alternâncias locais do repositório
Quando uma configuração de segurança personalizada **Enforced** é anexada a um repositório, os administradores do repositório veem esses controles esmaecidos em **Settings > Code security** com um aviso indicando gerenciamento por uma configuração da organização ou da empresa. Para conceder a um repositório individual uma exceção temporária (por exemplo, desabilitar atualizações de segurança do Dependabot em um serviço arquivado), você deve desvincular esse repositório para uma configuração de exceção separada ou definir o campo específico como `Not set` no modelo imposto.
:::

:::predict Preveja antes de verificar: sua organização cria uma configuração personalizada chamada `Baseline-Dev` com `Push protection: Enabled`, `Code scanning default setup: Not set` e `Enforcement: Enforced`, e a define como padrão para novos repositórios privados. Um novo repositório `billing-worker` é criado, e um Repository Admin abre Settings para desativar o Push Protection e habilitar o default setup do CodeQL. Qual ação tem sucesso?
Desativar o Push Protection é **bloqueado** porque o Push Protection está explicitamente `Enabled` dentro de uma configuração `Enforced`. Habilitar o default setup do CodeQL **tem sucesso** porque `code_scanning_default_setup` está como `Not set` em `Baseline-Dev`, deixando os administradores do repositório livres para configurar o CodeQL localmente.
:::

Retornando ao parque de 250 repositórios de engenharia, a equipe de plataforma atribui uma configuração personalizada imposta como o **padrão para todos os repositórios privados e internos recém-criados**, aplica a configuração padrão em 235 microsserviços e aplica uma segunda configuração imposta com `code_scanning_default_setup: not_set` aos 15 repositórios C++ personalizados para que seus workflows avançados permaneçam intactos enquanto Secret Protection e Dependabot continuam bloqueados.
