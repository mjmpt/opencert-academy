---
id: ghs-l-3.2
exam: github-advanced-security
lang: pt-br
title: "Alertas da cadeia de suprimentos, priorização com EPSS, Dependabot security updates e campanhas"
summary: "Faça triagem de Dependabot alerts usando CVSS, previsão de exploração EPSS e análise de alcançabilidade, automatize correções mínimas com Dependabot security updates e coordene remediações em escala via Security campaigns."
---

:::brief Enxurrada de CVEs na segunda-feira de manhã em 60 microsserviços
Durante o fim de semana, duas novas vulnerabilidades entraram no GitHub Advisory Database. O Advisory A traz pontuação CVSS de 9,8 em um parser XML dentro de `devDependencies` usado apenas por um gerador de documentação, com pontuação EPSS de 0,1%. O Advisory B traz pontuação CVSS de 7,5 em um roteador HTTP executando em produção em 28 serviços, com pontuação EPSS de 84% e exploração ativa confirmada em ambientes reais. Tratar a severidade CVSS isoladamente como fila de triagem faz engenheiros correrem atrás da ferramenta de desenvolvimento não explorada primeiro enquanto deixam APIs de produção expostas.
:::

## Como os Dependabot alerts disparam e exibem contexto

Os **Dependabot alerts** monitoram o dependency graph da branch padrão do seu repositório e notificam os mantenedores sempre que a versão de um pacote corresponde a uma vulnerabilidade conhecida no **GitHub Advisory Database**. Os alertas aparecem na aba **Security** do repositório e são consolidados nas visões do **Security Overview** da organização.

Cada Dependabot alert captura o contexto de que os engenheiros precisam antes de escrever uma correção:

- **Caminho do manifesto ou snapshot afetado**: Mostra exatamente o `package-lock.json`, `go.sum` ou alvo de build enviado que introduz a dependência.
- **Metadados do advisory**: Lista os identificadores **GHSA** e **CVE**, severidade **CVSS** (`Critical`, `High`, `Moderate`, `Low`), pontuação **EPSS**, faixa afetada e **primeira versão corrigida (first patched version)**.
- **Escopo da dependência**: Indica se o pacote está em escopo `runtime` (produção) ou `development` (apenas build/teste) quando o lockfile do ecossistema preserva metadados de escopo.
- **Chamadas vulneráveis / alcançabilidade**: Para linguagens e advisories suportados, o GitHub analisa se sua base de código realmente importa e chama a função vulnerável em vez de apenas instalar o pacote pai.

## Priorizando com CVSS, EPSS e alcançabilidade

Confiar apenas no CVSS provoca severa fadiga de alertas porque o CVSS mede impacto teórico no pior cenário assumindo que a falha seja alcançável e explorável. Combinar **CVSS**, **EPSS (Exploit Prediction Scoring System)**, **escopo da dependência** e **alcançabilidade** direciona as horas de engenharia para o risco real:

| Sinal de priorização | O que mede | Pontos fortes | Limitações se usado isoladamente |
|---|---|---|---|
| **Severidade CVSS** | Impacto técnico intrínseco (confidencialidade, integridade, disponibilidade) | Linha de base padronizada para SLAs de conformidade | Ignora se existem exploits reais ou se o código é alcançável |
| **Probabilidade e percentil EPSS** | Probabilidade orientada por dados de que um CVE seja explorado em ambiente real em até 30 dias | Destaca CVEs ativamente transformados em armas mesmo com CVSS High (7.x) | Cobre CVEs; zero-days recém-publicados podem subir rapidamente |
| **Escopo da dependência (`runtime` vs `dev`)** | Se o pacote vai para produção ou roda apenas em testes/ferramentas | Desprioriza rapidamente ferramentas exclusivas de build | Alguns pacotes de dev executados em CI ainda oferecem risco ao pipeline de build |
| **Alcançabilidade (chamadas vulneráveis)** | Verificação estática mostrando se o código do repo invoca o símbolo vulnerável | Corta falsa urgência em funções transitivas não utilizadas | Suportado apenas para linguagens e advisories selecionados |

No cenário da segunda-feira de manhã, o Advisory B (`runtime`, CVSS 7,5, EPSS 84%) supera imediatamente o Advisory A (`devDependencies`, CVSS 9,8, EPSS 0,1%). Você pode ordenar e filtrar Dependabot alerts diretamente na interface do GitHub ou no Security Overview usando limites de EPSS (como `epss_percentage:>0.5` ou ordenando por EPSS) e escopo (`scope:runtime`).

:::exam-lens Escolhendo entre Dependabot security updates e version updates
Na GH-500, mantenha **Dependabot security updates** e **Dependabot version updates** claramente separados:
- **Dependabot security updates** **não exigem arquivo `dependabot.yml`** (embora opções de `dependabot.yml` como `assignees`, `labels` e `groups` possam personalizar seus PRs). Eles rodam automaticamente **apenas quando existe um Dependabot alert aberto** e tentam atualizar somente o pacote vulnerável para a **menor versão corrigida** para minimizar quebras de compatibilidade.
- **Dependabot version updates** exigem versionar `.github/dependabot.yml` no repositório e abrem PRs agendados para manter dependências nas versões mais recentes mesmo quando existem **zero vulnerabilidades**.
:::

## Automatizando correções com Dependabot security updates

Quando **Dependabot security updates** está habilitado, o GitHub responde a todo novo Dependabot alert tentando abrir um pull request que atualiza o manifesto e lockfile afetados para a menor versão não vulnerável. Mecânicas essenciais para operações e questões de prova:

- **Pontuações de compatibilidade (Compatibility scores)**: Quando o Dependabot cria um PR de atualização de segurança, ele exibe um **compatibility score** calculado a partir das taxas de aprovação em testes de CI em repositórios públicos do GitHub que fizeram exatamente o mesmo incremento de versão. Uma pontuação de compatibilidade de 99% dá confiança aos revisores para fazer merge rapidamente.
- **Atualizações de segurança agrupadas (Grouped security updates)**: Em vez de inundar um repositório com 15 PRs de segurança separados para um único advisory de framework multipacote, **grouped security updates** combinam correções relacionadas em menos pull requests (configuradas via Security Configurations da organização ou `.github/dependabot.yml`).
- **Atualizações de dependências transitivas**: Se uma biblioteca vulnerável for transitiva, o Dependabot verifica se atualizar um pacote pai direto puxa a versão segura, ou atualiza a resolução do lockfile diretamente quando a restrição de versão do pacote pai permite a versão corrigida.
- **Desativação automática em repositórios inativos**: Para economizar processamento e evitar acúmulo de PRs obsoletos, o GitHub desativa automaticamente atualizações do Dependabot em repositórios sem commits, interações em PR ou atualizações de segurança mescladas por um longo período de inatividade (como 90 dias sem atividade).

:::warning Por que `dependabot.yml` sozinho não desabilita alertas de segurança
Adicionar regras `ignore` em `.github/dependabot.yml` impede que o Dependabot abra **pull requests de atualização** para dependências ignoradas ou incrementos major, mas **Dependabot alerts** continuam abrindo na aba Security a menos que sejam descartados ou tratados por uma **auto-triage rule**. Lembre-se sempre de que `dependabot.yml` controla a automação de pull requests, não a geração de alertas (além de fechar um alerta automaticamente quando um PR gerado sofre merge).
:::

## Coordenando remediações em larga escala com Security campaigns

Quando um advisory urgente afeta 28 repositórios de produção mantidos por oito equipes diferentes, notificações individuais de alerta se perdem em filtros de e-mail. As **Security campaigns** (disponíveis em organizações GitHub Team e Enterprise com GitHub Code Security ou Secret Protection) permitem que security managers agrupem alertas selecionados em uma campanha rastreada de remediação:

1. Filtre alertas abertos em toda a organização (por exemplo, Dependabot alerts `runtime` ou alertas com alto EPSS em repositórios de produção) e selecione-os para criar uma campanha com **título**, **orientação de remediação**, **gerente da campanha** e **data limite** claros.
2. O GitHub notifica os mantenedores dos repositórios e exibe a barra de progresso da campanha dentro da aba Security de cada repositório e no **Security Overview**.
3. À medida que as equipes fazem merge dos PRs de Dependabot security update, os alertas fecham automaticamente como `fixed` e o percentual de conclusão da campanha atualiza em tempo real sem acompanhamento manual em planilhas.

:::predict Preveja antes de conferir: uma organização configura `open-pull-requests-limit: 5` dentro de `.github/dependabot.yml` para atualizações de versão `npm`, e o repositório atualmente tem 5 PRs de atualização de versão abertos. Um CVE crítico atinge o `express` e gera um Dependabot alert. Os Dependabot security updates serão bloqueados por esse `open-pull-requests-limit`?
Os **Dependabot security updates** possuem seu próprio limite separado de pull requests (até 10 PRs simultâneos de atualização de segurança abertos por padrão), independente do `open-pull-requests-limit` configurado para **version updates** em `dependabot.yml` (salvo configuração cuidadosa específica para sobrescrever atualizações de segurança). Porém, se um PR de atualização de segurança falhar na resolução devido a restrições incompatíveis do pacote pai, você precisa atualizar o pacote pai direto manualmente.
:::

## Consultando EPSS e disparando atualizações de segurança pela CLI

Equipes de segurança inspecionam alertas abertos com alto EPSS na organização e verificam a habilitação do Dependabot security updates com `gh api`:

```bash
# List open runtime Dependabot alerts in an org sorted by EPSS score descending
gh api --paginate "orgs/octo-cloud/dependabot/alerts?state=open&scope=runtime" \
  --jq '[.[] | {
    repo: .repository.name,
    pkg: .security_vulnerability.package.name,
    severity: .security_vulnerability.severity,
    epss_pct: (.security_advisory.epss.percentage // 0),
    patched: .security_vulnerability.first_patched_version.identifier
  }] | sort_by(-.epss_pct) | .[:10]'

# Enable Dependabot security updates on a specific repository
gh api --method PUT repos/octo-cloud/api-gateway/automated-security-fixes
```

Observe como `PUT /repos/{owner}/{repo}/automated-security-fixes` ativa os Dependabot security updates programaticamente em repositórios que já estão com os Dependabot alerts ativos.

## Resolvendo a enxurrada de CVEs da segunda-feira

Aplicar triagem orientada por EPSS e atualizações automatizadas resolve a onda de alertas dos 60 microsserviços de forma limpa:

- **Ação imediata (Advisory B, CVSS 7,5, EPSS 84%, `runtime`)**: Consulte `/orgs/{org}/dependabot/alerts?state=open&scope=runtime`, verifique se **Dependabot security updates** está habilitado em todos os 28 repositórios de API afetados e lance uma **Security campaign** com prazo de 48 horas para que os responsáveis pelos serviços priorizem e façam merge dos PRs de versão mínima com altas pontuações de compatibilidade.
- **Ação postergada (Advisory A, CVSS 9,8, EPSS 0,1%, `dev`)**: Avalie se o parser XML é invocado com entradas não confiáveis no CI; caso contrário, agende sua atualização durante a manutenção normal de dependências da sprint em vez de acionar equipes de produção.
