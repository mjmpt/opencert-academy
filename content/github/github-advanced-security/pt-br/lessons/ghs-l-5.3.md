---
id: ghs-l-5.3
exam: github-advanced-security
lang: pt-br
title: "Personalizando suítes de consultas CodeQL e análise específica por linguagem"
summary: "Escolha entre as suítes default, security-extended e security-and-quality, configure paths-ignore, query-filters e pacotes CodeQL personalizados, e ajuste modelos de ameaça."
---

:::brief Ajustando a relação sinal-ruído em uma base de código legada em Python e Java
Uma equipe de engenharia de seguros executa o CodeQL com a suíte de consultas `security-and-quality` em uma plataforma Java e Python de 15 anos. Os pull requests ficam inundados com dezenas de avisos de manutenibilidade não relacionados à segurança e descobertas ruidosas dentro de `tests/fixtures/` e `legacy/vendor/`, levando desenvolvedores a silenciar notificações do CodeQL. Ao mesmo tempo, a equipe de segurança deseja detecção mais forte de algoritmos criptográficos fracos e injeção de comando em CLI local. Ajustar a suíte de consultas CodeQL, os filtros de caminho e os modelos de ameaça (threat models) alinha os alertas ao risco operacional real.
:::

## Comparando suítes de consultas integradas do CodeQL

O CodeQL fornece três suítes de consultas integradas principais por linguagem. Cada suíte equilibra precisão (baixos falsos positivos) contra abrangência (cobertura de regras mais ampla) e diagnósticos de manutenibilidade:

| Suíte de consultas | Consultas incluídas | Perfil de falsos positivos | Melhor adequação operacional |
|---|---|---|---|
| **`default`** | Consultas centrais de segurança de alta precisão e alta severidade | Falsos positivos muito baixos | Implantações iniciais na organização, portas rígidas de bloqueio em PR |
| **`security-extended`** | Todas as consultas `default` mais consultas de segurança de menor severidade ou precisão média | Moderado; captura falhas sutis de criptografia, SSRF e casos de borda | Serviços sensíveis à segurança, equipes revisadas por AppSec, campanhas |
| **`security-and-quality`** | Todas as consultas `security-extended` mais verificações de qualidade de código, código morto e manutenibilidade | Maior volume de alertas; mistura defeitos de qualidade com falhas de segurança | Auditorias de saúde do código quando regras não relacionadas à segurança não bloqueiam PRs |

No **default setup**, você pode alternar entre `default` e `security-extended` diretamente nas configurações do repositório ou da organização sem escrever YAML. Para executar `security-and-quality`, filtrar regras individuais, carregar consultas `.ql` personalizadas ou ajustar exclusões de caminho dentro do analisador CodeQL, mude para **advanced setup** e forneça um arquivo de configuração (ou passe `queries` / `packs` diretamente em `github/codeql-action/init@v3`).

## Configurando `.github/codeql/codeql-config.yml`

Um arquivo dedicado de configuração do CodeQL (comumente armazenado em `.github/codeql/codeql-config.yml` e referenciado via `config-file: ./.github/codeql/codeql-config.yml` em `init@v3`) mantém a governança de consultas separada da mecânica dos runners de CI. Você pode até referenciar um arquivo de configuração central armazenado em outro repositório privado na mesma organização (por exemplo, `config-file: my-org/security-configs/.github/codeql/org-config.yml@main`) para que dezenas de repositórios herdem regras consistentes de consultas.

Os blocos principais de configuração incluem:

- **`queries` e `disable-default-queries`**: Por padrão, especificar `queries` extras as anexa junto à suíte `default`. Defina `disable-default-queries: true` ao substituir completamente a suíte padrão (por exemplo, substituindo `default` por `security-extended`, ou executando apenas um pacote interno selecionado de consultas). Observe que `uses: security-extended` já inclui as consultas `default`, portanto definir `disable-default-queries: true` evita executar consultas `default` duas vezes ou conflitar com exclusões.
- **`paths` e `paths-ignore`**: Controla quais caminhos de código-fonte o CodeQL verifica (para linguagens interpretadas) ou dos quais relata resultados (para linguagens compiladas). Observe que, para linguagens compiladas, `paths-ignore` filtra alertas durante a análise em vez de pular a compilação.
- **`query-filters`**: Inclui ou exclui consultas específicas por `id`, `tags`, `severity` ou `precision` (por exemplo, excluindo `py/weak-sensitive-data-hashing` em um módulo de teste sem relevância de segurança, ou excluindo todas as consultas com a tag `experimental`).
- **`packs`**: Baixa pacotes de consultas CodeQL versionados ou extensões de modelo publicados no GitHub Container Registry (`ghcr.io`), como `my-org/custom-java-queries@1.2.0`.

```yaml
name: "Enterprise AppSec CodeQL Config"

disable-default-queries: true

queries:
  - uses: security-extended
  - uses: ./custom-queries/internal-auth.ql

paths:
  - src
  - services
paths-ignore:
  - "**/test/**"
  - "tests/fixtures/**"
  - "legacy/vendor/**"

query-filters:
  - exclude:
      id: java/overly-permissive-file-permissions
  - exclude:
      tags contain:
        - maintainability
```

:::exam-lens Entendendo como `disable-default-queries` interage com `queries`
Se você adicionar `uses: security-extended` em `queries:` sem definir `disable-default-queries: true`, o CodeQL executa tanto a suíte implícita `default` quanto `security-extended` (e quaisquer `query-filters` excluindo uma consulta `default` ainda funcionam, embora ocorra resolução redundante de suíte). Pior ainda: se você quiser executar *apenas* um pacote interno personalizado (`my-org/custom-pack`), omitir `disable-default-queries: true` continua executando também todas as consultas integradas de `default`.
:::

Agora configure um arquivo de configuração CodeQL de repositório na bancada do navegador.

```oca-lab
{
  "id": "ghs-l-5-3-codeql-config",
  "type": "code",
  "lang": "yaml",
  "file": ".github/codeql/codeql-config.yml",
  "title": "Personalizar suíte de consultas CodeQL, exclusões de caminho e filtros de consultas",
  "prompt": "Atualize codeql-config.yml para que o CodeQL desabilite a suíte padrão implícita, utilize security-extended, ignore arquivos test/** e exclua o ID de consulta ruidoso js/redundant-operation.",
  "trademark": "Simulação no navegador baseada na documentação do GitHub. GitHub, CodeQL e GitHub Advanced Security são marcas registradas da GitHub, Inc. A OpenCert Academy não é afiliada nem endossada pelo GitHub.",
  "starter": "name: Custom CodeQL Config\ndisable-default-queries: TODO_DISABLE\nqueries:\n  - uses: TODO_SUITE\npaths-ignore:\n  - TODO_PATH\nquery-filters:\n  - exclude:\n      id: TODO_QUERY_ID\n",
  "hint": "Defina disable-default-queries: true, uses: security-extended, paths-ignore: test/** e id: js/redundant-operation.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Substitua cada marcador TODO pelo valor de configuração necessário."
    }
  ],
  "tests": [
    {
      "name": "Desabilita consultas padrão implícitas",
      "mustMatch": "^disable-default-queries:\\s*true\\s*$",
      "okMsg": "Suíte padrão implícita desabilitada.",
      "failMsg": "Defina disable-default-queries: true."
    },
    {
      "name": "Habilita suíte de consultas security-extended",
      "mustMatch": "^\\s+-\\s+uses:\\s*security-extended\\s*$",
      "okMsg": "Suíte security-extended selecionada.",
      "failMsg": "Defina uses: security-extended em queries."
    },
    {
      "name": "Ignora caminhos test/**",
      "mustMatch": "^\\s+-\\s+[\"']?test/\\*\\*[\"']?\\s*$",
      "okMsg": "Caminhos de teste excluídos da análise.",
      "failMsg": "Adicione test/** em paths-ignore."
    },
    {
      "name": "Exclui js/redundant-operation",
      "mustMatch": "^\\s+id:\\s*js/redundant-operation\\s*$",
      "okMsg": "ID de consulta ruidosa filtrado.",
      "failMsg": "Defina id: js/redundant-operation em query-filters exclude."
    }
  ]
}
```

## Modelos de ameaça e ajuste de análise específico por linguagem

Além de selecionar consultas, o CodeQL modela **quais origens de entrada são consideradas não confiáveis** usando **modelos de ameaça (threat models)**. Por padrão, o CodeQL ativa o modelo de ameaça **`remote`**, tratando sockets de rede, cabeçalhos de requisição HTTP, parâmetros de URL e payloads externos de webhook como origens de contaminação não confiáveis.

Para ferramentas de CLI, clientes desktop, processadores em lote ou auxiliares de CI que processam arquivos locais não confiáveis, variáveis de ambiente ou entrada padrão, você pode habilitar o modelo de ameaça **`local`** em `github/codeql-action/init@v3` (ou dentro de `codeql-config.yml`):

```yaml
- name: Initialize CodeQL with extended threat model
  uses: github/codeql-action/init@v3
  with:
    languages: java-kotlin, python
    threat-models: remote, local
    config-file: ./.github/codeql/codeql-config.yml
```

Habilitar `local` junto com `remote` instrui o CodeQL a rastrear argumentos de linha de comando (`sys.argv`, `args[]`), leituras de arquivos locais e variáveis de ambiente como possíveis origens controladas por invasores. Como origens `local` são benignas em serviços de backend estritamente isolados, ative `local` seletivamente em utilitários CLI, parsers e ferramentas de desenvolvedor em vez de aplicá-lo globalmente a todos os microsserviços web.

Para **cobertura de frameworks específicos por linguagem**, o CodeQL conta com **pacotes de modelo (model packs / data extensions)** para compreender wrappers internos proprietários (por exemplo, um framework RPC interno em Java ou auxiliar personalizado de banco em Python). Em vez de reescrever consultas `.ql` complexas, as equipes de segurança escrevem modelos de extensão de dados em YAML declarando assinaturas personalizadas de `sourceModel`, `sinkModel` e `summaryModel` e os publicam em um pacote de extensão CodeQL, permitindo que consultas padrão `security-extended` rastreiem contaminação com precisão através dos SDKs internos da empresa.

Além disso, **pacotes de consultas (query packs)** permitem que equipes de AppSec empacotem e versionem regras `.ql` e bibliotecas `.qll` personalizadas junto a um manifesto `qlpack.yml` e os publiquem no GitHub Packages (`ghcr.io`). Referenciar um pacote publicado dentro de `codeql-config.yml` via `packs: [my-org/internal-auth-queries@1.4.0]` evita duplicar arquivos `.ql` brutos em dezenas de repositórios e permite fixação semântica de versão entre linhas de produto.

:::warning Filtros de caminho não impedem o CodeQL de executar em gatilhos de workflow
Lembre-se da diferença entre `on.pull_request.paths-ignore` em `.github/workflows/codeql.yml` e `paths-ignore` dentro de `codeql-config.yml`. Colocar `tests/fixtures/**` dentro de `codeql-config.yml` orienta o CodeQL a pular ou filtrar descobertas desses diretórios enquanto ainda executa o workflow e satisfaz verificações obrigatórias de status de PR. Colocar `paths-ignore` no gatilho do workflow do GitHub Actions pula toda a execução do workflow.
:::

## Governando pacotes de consultas personalizados e validação de implantação

Promover um pacote de consultas `.ql` personalizado ou um `codeql-config.yml` modificado em dezenas de repositórios traz o mesmo risco operacional de implantar uma nova regra de WAF em modo de bloqueio. Implante alterações de detecção em três fases controladas:

1. **Avalie em repositórios representativos**: Execute o pacote de consultas candidato em dois ou três serviços ativos com frameworks diferentes, registrando a sobrecarga de tempo de execução e o volume de alertas em comparação com a linha de base da suíte `security-extended`.
2. **Publique com tags de versionamento semântico**: Publique pacotes de consultas (query packs) e pacotes de extensão (extension packs) no GitHub Packages (`ghcr.io`) usando tags imutáveis para que as equipes possam fixar versões validadas (`@1.4.0`) e reverter de forma limpa caso uma nova regra introduza falsos positivos.
3. **Meça a relação sinal-ruído antes de impor bloqueios**: Colete os resultados de triagem (`fixed` vs `false positive`) durante uma janela consultiva antes de adicionar a categoria da consulta a um ruleset bloqueante de repositório.

Essa implantação em etapas preserva a confiança dos desenvolvedores nas verificações do CodeQL enquanto amplia continuamente a cobertura de detecção para frameworks específicos da organização e invariantes internas de segurança.

:::predict Preveja antes de verificar: sua ferramenta CLI em Java lê arquivos de configuração `.xml` não confiáveis do disco (`Files.readString`) e passa os valores para um parser XML. Sob as configurações padrão do CodeQL (`threat-models: remote`), a vulnerabilidade XXE não é sinalizada. Por quê, e qual única alteração a expõe?
Sob o modelo de ameaça padrão **`remote`**, leituras do sistema de arquivos local são tratadas como confiáveis. Adicionar **`threat-models: remote, local`** (seja em `init@v3` ou em `codeql-config.yml`) marca leituras de arquivos locais e argumentos de CLI como origens não confiáveis, permitindo que a consulta XXE existente rastreie o caminho de contaminação.
:::

Retornando à equipe de engenharia de seguros, substituir `security-and-quality` por `security-extended` dentro de `.github/codeql/codeql-config.yml`, excluir `tests/fixtures/**` e `legacy/vendor/**`, filtrar tags ruidosas de manutenibilidade e habilitar o modelo de ameaça `local` apenas em seus utilitários de ingestão CLI restaura a confiança dos desenvolvedores enquanto detecta falhas de maior risco.
