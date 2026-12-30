---
id: ghs-l-3.1
exam: github-advanced-security
lang: pt-br
title: "Dependency graph, GitHub Advisory Database e exportações de SBOM"
summary: "Entenda como o GitHub constrói o dependency graph a partir de manifestos, lockfiles e da Dependency Submission API, cruza pacotes com o GitHub Advisory Database e exporta SBOMs SPDX."
---

:::brief Questionário de compras de cliente corporativo
Um cliente corporativo da área de saúde solicita um **Software Bill of Materials (SBOM)** legível por máquina para seus serviços backend em Java e Node.js antes da renovação do contrato. Quando o gerente de releases exporta o SBOM do repositório Java, apenas 14 pacotes diretos de `pom.xml` aparecem, deixando de fora 110 bibliotecas transitivas baixadas pelo Maven durante o build. Enquanto isso, o serviço Node.js exporta cada dependência aninhada de forma limpa. Entender como o GitHub constrói o **dependency graph** explica a lacuna imediatamente.
:::

## Como o GitHub constrói o dependency graph

O **dependency graph** (grafo de dependências) é a base para Dependabot alerts, Dependabot security updates, Dependency Review e exportações de SBOM. Disponível em todos os planos do GitHub (habilitado por padrão em repositórios públicos e opt-in no nível de repositório ou organização para repositórios privados), ele rastreia dois relacionamentos na **branch padrão** de um repositório:

- **Dependencies (Dependências)**: Ecossistemas upstream, bibliotecas e workflows do GitHub Actions dos quais o seu repositório depende.
- **Dependents (Dependentes)**: Repositórios públicos ou internos e pacotes no GitHub que dependem do seu repositório (visíveis quando seu pacote é publicado e rastreado).

O GitHub preenche o dependency graph usando três mecanismos de entrada distintos, cada um gerando um nível diferente de visibilidade sobre pacotes **diretos** versus **transitivos (indiretos)**:

| Fonte de entrada | Arquivos ou mecanismo típicos | Dependências diretas | Dependências transitivas | Versões exatas fixadas |
|---|---|---|---|---|
| **Apenas arquivos de manifesto** | `package.json`, `pom.xml`, `requirements.txt`, `pyproject.toml` | Sim | Não (salvo se houver lockfile ou submissão de build) | Frequentemente faixas de versão (`^4.18.0`) |
| **Lockfiles** | `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `go.sum`, `Cargo.lock`, `poetry.lock` | Sim | Sim | Sim (versões exatas resolvidas) |
| **Dependency Submission API** | Workflow de CI ou ferramenta de build (plugins Maven/Gradle, detectores Go/C++) enviando snapshots de dependências em tempo de build | Sim | Sim (resolvidas durante o build real) | Sim (reflete flags de build e matriz de SO) |

Como o `pom.xml` declara apenas dependências diretas e não tem um lockfile padrão versionado, o analisador estático do GitHub sozinho enxerga apenas aqueles 14 artefatos diretos em Java. Executar um workflow do GitHub Actions usando uma action de submissão de dependências Maven ou Gradle (ou **automatic dependency submission** para ecossistemas suportados no GitHub Code Security) resolve a árvore completa de dependências do Maven durante o build e envia um snapshot para a **Dependency Submission API** do GitHub, trazendo todas as 110 dependências transitivas para o grafo.

:::exam-lens Por que lockfiles e snapshots de build determinam a precisão dos alertas
Na GH-500, cenários frequentemente perguntam por que um repositório recebe um Dependabot alert para uma biblioteca transitiva vulnerável em Node.js ou Go enquanto um repositório Maven ou Gradle deixa escapar vulnerabilidades transitivas. A análise estática de `package-lock.json` ou `go.sum` revela pacotes transitivos automaticamente, ao passo que ecossistemas sem lockfiles versionados (como Maven, Gradle ou builds C/C++) exigem a **Dependency Submission API** durante builds de CI para capturar dependências transitivas.
:::

## Cruzando pacotes no GitHub Advisory Database

Assim que o dependency graph conhece as coordenadas dos pacotes (ecossistema, nome do pacote e versão), o GitHub cruza continuamente esses dados com o **GitHub Advisory Database**. Diferente de feeds brutos de CVE isolados, o GitHub Advisory Database combina múltiplos fluxos verificados de inteligência:

1. **Advisories revisados pelo GitHub**: Curados por pesquisadores de segurança do GitHub com nomes de pacotes verificados, faixas exatas de versões afetadas, versões corrigidas, pontuações CVSS, classificações CWE e identificadores **GHSA** específicos do ecossistema ao lado de IDs **CVE** padrão.
2. **National Vulnerability Database (NVD) e avisos de fabricantes**: Mapeados para ecossistemas de pacotes suportados (`npm`, `pip`, `maven`, `nuget`, `rubygems`, `go`, `cargo`, `composer`, `pub`, `actions` e outros).
3. **Advisories de malware**: Entradas sinalizando pacotes maliciosos publicados em registros públicos (frequentemente atribuídos com severidade crítica para que as equipes os removam imediatamente).

Sempre que o GitHub adiciona ou atualiza um advisory no banco de dados, ou sempre que um push na branch padrão modifica um manifesto, lockfile ou snapshot de dependências enviado, o Dependabot reavalia o dependency graph sem esperar um job agendado de CI.

:::warning Limitações com código bifurcado (forked) e embutido (vendored)
O dependency graph analisa manifestos de pacotes reconhecidos, lockfiles, arquivos de workflow do GitHub Actions (`.github/workflows/*.yml`) e snapshots da Dependency Submission API. Se uma equipe copia uma biblioteca C de terceiros ou um bundle JavaScript diretamente para dentro de `vendor/` sem manifesto ou snapshot de build, o dependency graph **não** inventariará essa cópia embutida automaticamente.
:::

## Exportando Software Bills of Materials (SBOMs) em SPDX

Normas de conformidade como a Executive Order 14028, diretrizes da FDA para dispositivos médicos e questionários de compras corporativas exigem cada vez mais **SBOMs** legíveis por máquina. O GitHub exporta o dependency graph de qualquer repositório no formato JSON padrão da indústria **SPDX** (System Package Data Exchange) diretamente pela interface do repositório (**Insights** -> **Dependency graph** -> **Export SBOM**) ou pela REST API.

Cada documento SPDX exportado inclui:

- **Metadados do documento**: `spdxVersion` (`SPDX-2.3`), carimbo de data e hora da criação, ferramenta criadora (`GitHub.com-Dependency-Graph`) e namespace do documento.
- **Array Packages**: Cada dependência rastreada com seu nome, `versionInfo` resolvida, `licenseConcluded` ou `licenseDeclared` declarada/detectada (quando disponível nos metadados do registro) e uma referência externa **Package URL (`purl`)** (por exemplo, `pkg:npm/express@4.19.2`).
- **Relacionamentos**: Arestas `DESCRIBES` e `DEPENDS_ON` ligando o pacote raiz do repositório aos componentes diretos e transitivos.

Lembre-se de que um SBOM é tão completo quanto o dependency graph subjacente. Se um repositório omite lockfiles ou submissões de dependências em tempo de build, seu JSON SPDX exportado também omite componentes transitivos. Exportar um SBOM também fornece às equipes de compras e resposta a incidentes um inventário pontual que pode ser consultado offline durante divulgações zero-day, como pesquisar todos os SBOMs de releases arquivadas por um nome e versão de pacote recém-afetado sem precisar clonar tags históricas novamente ou reconstruir imagens de contêiner antigas. Ao avaliar a completude dos SBOMs em um portfólio corporativo, verifique se cada serviço compilado gera um snapshot antes da criação da tag de release.

:::predict Preveja antes de conferir: seu repositório usa `requirements.txt` com faixas abertas `>=` e sem lockfile, e o `Dependabot` está habilitado. O GitHub consegue exportar um SBOM SPDX, e qual limitação aparece dentro da lista `packages` exportada?
O GitHub **consegue** exportar um SBOM JSON SPDX a partir de `requirements.txt`, pois o analisador estático de manifestos ainda preenche as dependências diretas. Contudo, sem um lockfile ou um snapshot de build da Dependency Submission API, o SBOM listará apenas os pacotes **diretos** com as strings de restrição declaradas, em vez das versões exatas resolvidas e das dependências Python **transitivas**.
:::

## Inspecionando o dependency graph e exportando SBOMs com a CLI

Engenheiros de plataforma e release automatizam a coleta de SBOMs em pipelines de release usando `gh api` para que cada release marcada com tag arquive um artefato SPDX verificado:

```bash
# Export a repository's current dependency graph as SPDX JSON
gh api /repos/octo-health/patient-portal/dependency-graph/sbom > sbom-patient-portal.spdx.json

# Summarize package count and sample PURLs from the exported SPDX SBOM
jq '{
  spdxVersion: .sbdxVersion // .sbom.spdxVersion,
  name: .sbom.name,
  packageCount: (.sbom.packages | length),
  samplePackages: (.sbom.packages[:5] | map({name: .name, version: .versionInfo, license: .licenseConcluded}))
}' sbom-patient-portal.spdx.json

# Check whether automatic dependency graph is enabled via repository metadata
gh api repos/octo-health/patient-portal \
  --jq '{dependency_graph: .security_and_analysis.dependency_graph.status}'
```

Observe que o endpoint REST `/repos/{owner}/{repo}/dependency-graph/sbom` encapsula o payload SPDX sob um objeto de nível superior `.sbom`. Extrair `.sbom` na automação de release produz um documento JSON SPDX 2.3 independente pronto para scanners de conformidade posteriores ou portais de entrega ao cliente.

## Resolvendo a lacuna do SBOM de compras na saúde

Para entregar SBOMs completos tanto para o serviço Node.js quanto para o Java antes da renovação do contrato:

- **Serviço Node.js**: Mantenha `package-lock.json` versionado e sincronizado na `main`; o analisador nativo do GitHub já captura pacotes npm diretos e transitivos na exportação SPDX.
- **Serviço Java**: Adicione uma etapa no workflow do GitHub Actions (ou habilite automatic dependency submission para Java caso utilize o GitHub Code Security) que resolva a árvore de dependências Maven durante builds de CI e envie snapshots pela **Dependency Submission API**.
- **Arquivamento de releases**: Execute `gh api /repos/{owner}/{repo}/dependency-graph/sbom` no seu workflow de release para armazenar o JSON SPDX `.sbom` completo junto aos artefatos de build assinados.
