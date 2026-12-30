---
id: ghs-l-2.4b
exam: github-advanced-security
lang: pt-br
title: "Criando, testando e gerenciando padrões personalizados de segredos"
summary: "Construa padrões regex personalizados de alta precisão para tokens proprietários, refine a acurácia com contexto anterior/posterior e requisitos adicionais de correspondência, valide com dry runs e promova padrões para o push protection."
---

:::brief Vazamento de token interno de faturamento ignorado por detectores de parceiros
Sua equipe de plataforma emite tokens de serviço internos formatados como `OCTO_LIVE_` seguidos de 32 caracteres hexadecimais (por exemplo, `OCTO_LIVE_9a4f...`). Como esses tokens são proprietários da empresa, e não emitidos por um fabricante de nuvem externo no programa de parceiros do GitHub, padrões de parceiros não os reconhecem. Na semana passada, um desenvolvedor colou um deles em um script compartilhado de implantação, e uma primeira tentativa de regex (`[A-Za-z0-9_]{42}`) gerou 1.800 falsos positivos em nomes de funções e hashes de commit.
:::

## Níveis de escopo para padrões personalizados de segredos

Padrões personalizados (custom patterns) estendem o Secret Protection para credenciais proprietárias, chaves internas de assinatura e strings de ambiente customizadas. Você pode definir padrões personalizados em três níveis hierárquicos distintos (disponíveis em repositórios com **GitHub Secret Protection** habilitado):

- **Nível de repositório**: Criado por Repository Admins em **Settings** -> **Advanced Security** -> **Secret Protection** -> **Custom patterns**. Aplica-se estritamente àquele único repositório.
- **Nível de organização**: Criado por Organization Owners ou Security Managers em **Settings** -> **Advanced Security** -> **Global settings** (ou **Custom patterns**) da organização. Avaliado em todos os repositórios com Secret Protection na organização.
- **Nível empresarial (Enterprise)**: Criado por Enterprise Administrators nas políticas empresariais de **Code security** / **Secret Protection**, impondo detecção uniforme em todas as organizações da empresa.

Mantenha os escopos dos padrões limpos: defina tokens corporativos como `OCTO_LIVE_` uma única vez no nível de **organização** ou **empresa** em vez de duplicar a regex em 120 repositórios. Reserve padrões no nível de repositório para segredos legados de uma única aplicação que gerariam ruído em outros lugares.

## Anatomia de um padrão personalizado de alta precisão

Uma regex ingênua que casa qualquer string alfanumérica inunda as equipes com alertas falsos. O GitHub estrutura padrões personalizados em quatro campos distintos de correspondência para que você ancore contexto e filtre valores fictícios sem escrever expressões monolíticas frágeis:

| Campo do padrão | Finalidade | Exemplo para token interno `OCTO_LIVE_` |
|---|---|---|
| **Pattern name** | Rótulo legível exibido em alertas, bloqueios `GH013` e saída da API | `Octo Internal Live Service Token` |
| **Secret format** | Expressão regular que corresponde ao valor do segredo em si | `OCTO_LIVE_[0-9a-f]{32}` |
| **Before secret** | Regex que corresponde ao texto obrigatório imediatamente antes do segredo (padrão `\A\|[^A-Za-z0-9_]`) | `(?:OCTO_TOKEN\|api_key)\s*[:=]\s*["']?` |
| **After secret** | Regex que corresponde ao texto obrigatório imediatamente após o segredo (padrão `\z\|[^A-Za-z0-9_]`) | `["']?(?:\s\|$\|;)` |
| **Additional match requirements** | Regexes secundárias **Must match** ou **Must not match** testadas contra o segredo candidato | Must not match: `^OCTO_LIVE_(?:0{32}\|deadbeef)` |

Separar **Before secret** e **After secret** de **Secret format** garante que o destaque do alerta e a correspondência de linha do push protection isolem a credencial de forma limpa. Usar **Additional match requirements** (`Must match` / `Must not match`) elimina strings placeholder previsíveis como `OCTO_LIVE_00000000000000000000000000000000` ou exemplos de documentação como `OCTO_LIVE_example...` sem complicar a regex principal.

:::exam-lens Quantificadores limitados e segurança de regex
O GitHub avalia padrões personalizados usando um motor regex de tempo linear e alta vazão (estilo Hyperscan/RE2) em todo o histórico dos repositórios. Repetições ilimitadas (`.*` ou `.+` dentro de formatos de segredo), lookaheads/lookbehinds arbitrários ou quantificadores aninhados ambíguos como `(a+)+` são rejeitados ou falham na validação. Sempre use **quantificadores limitados** (como `{32}` ou `{16,64}`), classes explícitas de caracteres (`[0-9a-f]` em vez de `.`) e grupos simples sem backtracking.
:::

## Testando com dry runs e geração de regex com Copilot

Antes de publicar um padrão personalizado para gerar alertas reais ou bloquear pushes na organização, execute um **dry run**:

1. **Rascunhe a regex (opcionalmente com o Copilot)**: No formulário Custom Patterns do GitHub, você pode descrever o formato do segredo em texto simples e fornecer exemplos de correspondência para que o Copilot gere uma expressão regular inicial, revisando e restringindo as classes de caracteres em seguida.
2. **Selecione repositórios de teste representativos**: Escolha de 3 a 10 repositórios (incluindo um monorepo de alto tráfego, um repositório rico em testes e o repositório de serviço que usa o token) e clique em **Save and dry run**.
3. **Inspecione as correspondências do dry run**: Dry runs analisam commits históricos **sem criar alertas visíveis nem notificar desenvolvedores**. Revise os exemplos retornados: se aparecerem UUIDs, hashes de build ou placeholders de testes unitários, aperte **Before secret** ou adicione um filtro **Must not match** e execute o dry run novamente.
4. **Publique primeiro apenas como alerta e depois habilite o push protection**: Assim que a precisão do dry run estiver limpa, publique o padrão. Deixe coletar alertas por alguns dias; se não surgirem falsos positivos ruidosos, habilite o **Push protection** nesse padrão personalizado para que futuros commits contendo tokens `OCTO_LIVE_` sejam bloqueados antes de chegar ao repositório.

:::warning Habilitando push protection em um padrão personalizado não testado
Ativar o push protection imediatamente em um padrão personalizado novo e amplo pode travar pushes de todos os desenvolvedores da organização caso um trecho de documentação ou hash coincida por acidente. Sempre verifique taxas de falsos positivos via **dry run** primeiro, publique em modo de alerta para confirmar o sinal em produção e só então inclua o padrão no push protection.
:::

## Laboratório de código: criando uma especificação limpa de padrão personalizado

Complete a especificação YAML ilustrativa de padrão personalizado abaixo para o token interno `OCTO_LIVE_` de modo que use correspondência hexadecimal limitada exata, exija um prefixo realista de atribuição, rejeite placeholders só de zeros e habilite a validação em dry run antes do push protection.

```oca-lab
{
  "id": "ghs-l-2-4b-custom-pattern",
  "type": "code",
  "lang": "yaml",
  "file": "custom-pattern-spec.yaml",
  "title": "Projete um padrão personalizado de segredos de alta precisão no GitHub",
  "prompt": "Atualize custom-pattern-spec.yaml para corresponder a OCTO_LIVE_ seguido por exatamente 32 dígitos hexadecimais minúsculos, defina before_secret para exigir uma chave de atribuição, exclua placeholders só de zeros em must_not_match e defina dry_run: true.",
  "trademark": "Especificação ilustrativa de padrão personalizado modelando campos do GitHub Secret Protection. GitHub é uma marca comercial da GitHub, Inc. A OpenCert Academy não é afiliada nem endossada pelo GitHub.",
  "starter": "name: Octo Internal Live Service Token\nscope: organization\nsecret_format: TODO_REGEX\nbefore_secret: TODO_BEFORE\nafter_secret: \"[\\\"']?(?:\\\\s|$)\"\nadditional_match_requirements:\n  must_not_match: \"TODO_PLACEHOLDER\"\ndry_run: false\npush_protection: false\n",
  "hint": "Defina secret_format como OCTO_LIVE_[0-9a-f]{32}, before_secret como (?:OCTO_TOKEN|api_key)\\s*[:=]\\s*[\"']?, must_not_match como ^OCTO_LIVE_0{32}$ e dry_run: true.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Substitua todo marcador TODO por uma regex ou valor booleano concreto."
    },
    {
      "match": "\\.\\*",
      "why": "Evite curingas ilimitados .* em secret_format; use uma classe explícita de caracteres e o quantificador {32}."
    }
  ],
  "tests": [
    {
      "name": "Usa secret_format limitado de 32 caracteres hexadecimais minúsculos",
      "mustMatch": "^secret_format: +[\"']?OCTO_LIVE_\\[0-9a-f\\]\\{32\\}[\"']? *\\r?$",
      "okMsg": "secret_format corresponde a OCTO_LIVE_ mais 32 caracteres hexadecimais minúsculos.",
      "failMsg": "Defina secret_format: OCTO_LIVE_[0-9a-f]{32}"
    },
    {
      "name": "Ancora before_secret ao contexto de atribuição",
      "mustMatch": "^before_secret: +.*(?:OCTO_TOKEN|api_key).*[:=].*\\r?$",
      "okMsg": "before_secret reduz falsos positivos ao verificar o contexto de atribuição.",
      "failMsg": "Defina before_secret para corresponder a OCTO_TOKEN ou api_key seguido de : ou =."
    },
    {
      "name": "Exclui tokens placeholder só de zeros em must_not_match",
      "mustMatch": "^ {2}must_not_match: +[\"']?\\^?OCTO_LIVE_0\\{32\\}\\$?[\"']? *\\r?$",
      "okMsg": "must_not_match filtra tokens fictícios compostos só por zeros.",
      "failMsg": "Defina must_not_match como ^OCTO_LIVE_0{32}$."
    },
    {
      "name": "Habilita dry_run antes de ativar o push protection",
      "mustMatch": "^dry_run: +true *\\r?$",
      "okMsg": "dry_run está habilitado para que correspondências históricas possam ser revisadas antes de alertar.",
      "failMsg": "Defina dry_run: true para validar primeiro contra repositórios de exemplo."
    }
  ]
}
```

## Automatizando a inspeção de padrões personalizados pela REST API

Administradores de organização podem listar, inspecionar e gerenciar padrões personalizados no nível organizacional programaticamente usando `gh api`:

```bash
# List custom secret patterns defined for an organization
gh api orgs/octo-platform/secret-scanning/custom-patterns \
  --jq '.[] | {id: .id, name: .name, version: .version, push_protection_enabled: .push_protection_enabled}'

# Inspect a specific custom pattern definition and its match rules
gh api orgs/octo-platform/secret-scanning/custom-patterns/42 \
  --jq '{name: .name, secret_format: .secret_format, before_secret: .before_secret, push_protection_enabled: .push_protection_enabled}'
```

Acompanhar `.version` e `.push_protection_enabled` na automação garante que as equipes de segurança saibam quais padrões estão bloqueando pushes ativamente versus rodando em modo somente alerta.

## Validando a qualidade de padrões personalizados entre repositórios

Trate padrões personalizados de segredos como regras de firewall em produção: teste a especificidade, meça o volume de correspondências e aposente expressões substituídas de forma limpa. Antes de publicar uma regra no nível de organização ou empresa, verifique três pontos em sua amostra de homologação. Primeiro, confirme que a regex não pode provocar backtracking catastrófico (ReDoS) substituindo quantificadores ilimitados, como `.*`, por classes de caracteres limitadas e comprimentos explícitos. Segundo, teste pelo menos cinco strings positivas realistas junto a cinco fixtures negativas parecidas (hashes de commit, UUIDs, linhas de log mascaradas e placeholders de documentação) para que as regras `before_secret` e `must_not_match` mantenham o ruído próximo de zero. Terceiro, registre uma equipe interna proprietária e uma URL do playbook de rotação para cada padrão personalizado, para que os desenvolvedores que encontrarem um bloqueio de push protection saibam imediatamente como revogar e substituir uma credencial interna exposta em vez de tentar improvisar uma exceção.

:::predict Preveja antes de conferir: você define um padrão personalizado da organização para `OCTO_LIVE_[0-9a-f]{32}` e o publica após um dry run limpo, sem habilitar a opção de push protection nesse padrão personalizado. Um desenvolvedor faz commit de um token correspondente em uma nova branch e executa `git push`. O que acontece?
O push **tem sucesso** porque o push protection ainda não está habilitado nesse padrão personalizado, e o GitHub gera um **alerta de secret scanning** de forma assíncrona na aba Security do repositório. Para barrar futuros commits contendo tokens `OCTO_LIVE_` antes que cheguem ao repositório, abra as configurações do padrão personalizado e habilite o **Push protection** para ele.
:::

## Corrigindo a lacuna do token interno de faturamento

Aplicar as melhores práticas de padrões personalizados elimina tanto o vazamento não detectado quanto os 1.800 falsos positivos:

- **Substitua a regex genérica por `OCTO_LIVE_[0-9a-f]{32}`** no nível da **organização** para que todos os repositórios de serviço compartilhem uma regra única e oficial.
- **Adicione contexto `before_secret` / `after_secret`** e uma regra **`must_not_match`** para zeros fictícios (`^OCTO_LIVE_0{32}$`) e prefixos de teste conhecidos.
- **Valide com um dry run** em repositórios representativos, publique primeiro em modo de alerta para auditar vazamentos existentes, rotacione quaisquer tokens expostos e então promova o padrão para o **push protection**.
