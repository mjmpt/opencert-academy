---
id: ghs-l-6.1
exam: github-advanced-security
lang: pt-br
title: "Implantando suítes de segurança do GitHub entre empresa, organização e repositórios"
summary: "Planeje implantações em fases do GitHub Code Security e do GitHub Secret Protection entre os níveis de empresa, organização e repositório, considerando as diferenças arquiteturais entre GHEC e GHES."
---

:::brief Implantação de segurança corporativa em ambientes na nuvem e on-premises
Uma empresa global de manufatura opera 14 organizações no GitHub Enterprise Cloud (GHEC) ao lado de um appliance GitHub Enterprise Server (GHES) isolado da rede (air-gapped) executando repositórios proprietários de firmware embarcado. A liderança adquiriu licenças autônomas do **GitHub Secret Protection** para todos os 1.200 desenvolvedores e licenças do **GitHub Code Security** para os 450 engenheiros que constroem plataformas voltadas a clientes. A equipe de plataforma precisa de um plano de implantação em fases que respeite os limites de licenciamento, diferencie direitos de repositórios públicos vs. privados e considere as restrições de infraestrutura do GHES.
:::

## Entendendo as suítes do GitHub Security e o escopo de licenciamento

O GitHub entrega seus recursos de segurança de aplicações por meio de dois produtos modulares de segurança (anteriormente agrupados exclusivamente como **GitHub Advanced Security**, ou GHAS):

- **GitHub Secret Protection**: Abrange alertas de verificação de segredos, Push Protection, verificações de validade para tokens de parceiros suportados, padrões personalizados de segredos e detecção genérica de senhas assistida por IA.
- **GitHub Code Security**: Abrange verificação de código com CodeQL e SARIF de terceiros, Copilot Autofix, atualizações de segurança e regras de triagem automática do Dependabot e imposição de Dependency Review.

Ambas as suítes medem o consumo de licenças por **committers ativos** em uma janela móvel de **90 dias** entre **repositórios privados e internos** onde o produto está habilitado. Se um desenvolvedor faz commit em cinco repositórios privados habilitados dentro da mesma empresa, o GitHub contabiliza esse desenvolvedor como **um único** assento de committer licenciado. No GitHub.com, **repositórios públicos** recebem recursos principais de verificação de código, verificação de segredos e segurança de dependências sem custo adicional de licença e sem consumir assentos pagos.

Como o GitHub oferece Code Security e Secret Protection de forma independente, uma empresa pode habilitar o **Secret Protection** amplamente em toda organização (para barrar vazamentos de credenciais em qualquer lugar) enquanto delimita o **Code Security** a organizações de aplicações de alto risco ou ondas graduais de implantação.

## Hierarquia de implantação em múltiplas camadas: empresa, organização e repositório

Implantar suítes de segurança um repositório por vez gera desvio de configuração e deixa repositórios recém-criados desprotegidos. Em vez disso, o GitHub estrutura a administração em três níveis aninhados:

1. **Nível de empresa (Enterprise)**: Proprietários da empresa monitoram o consumo total de committers ativos, definem **políticas de segurança corporativas (enterprise security policies)** (controlando se organizações podem habilitar Code Security ou Secret Protection, ou proibindo-os em orgs específicas) e criam **configurações de segurança corporativas** que podem ser publicadas para organizações membros.
2. **Nível de organização (Organization)**: Proprietários da organização e **Security Managers** criam ou aplicam **configurações de segurança (security configurations)** (como *GitHub recommended* ou configurações personalizadas) em todos os repositórios, grupos selecionados de repositórios ou repositórios recém-criados por padrão. Eles acompanham adoção, tendências de alertas e lacunas de cobertura no **Security Overview**.
3. **Nível de repositório (Repository)**: Administradores de repositório habilitam ou personalizam recursos (por exemplo, alternar o CodeQL do default setup para um workflow avançado `.github/workflows/codeql.yml`), a menos que uma configuração de segurança da organização ou da empresa bloqueie explicitamente essas definições por imposição.

Uma sequência comprovada de implantação corporativa ocorre em quatro estágios:

1. **Visibilidade de linha de base (Semana 1)**: Habilite o **Security Overview** e o grafo de dependências nas organizações alvo e estime a contagem de committers ativos em **Enterprise Settings > Billing** (ou via REST API) antes de ativar alternâncias de imposição.
2. **Defesa de credenciais no push (Semanas 2 a 3)**: Implante **Secret Protection** com **Push Protection** primeiro em repositórios privados e internos para que novos vazamentos parem imediatamente enquanto as equipes fazem triagem dos alertas históricos de segredos.
3. **Piloto não bloqueante do Code Security (Semanas 4 a 6)**: Habilite **Code Security** (começando com **default setup** do CodeQL e a suíte de consultas `default`) em repositórios piloto sem conjuntos de regras que bloqueiem o merge, verificando a capacidade dos runners e a adoção do Autofix.
4. **Imposição e campanhas (Semana 7+)**: Vincule **conjuntos de regras (rulesets)** de branch bloqueando alertas High/Critical recém-introduzidos em `main`, habilite o **descarte delegado de alertas** e lance **campanhas de segurança** para zerar alertas legados.

:::exam-lens Comportamento em repositórios públicos vs. privados
Lembre-se de como a visibilidade altera a disponibilidade de recursos e o licenciamento no GH-500. No GitHub.com, **repositórios públicos** incluem verificação CodeQL, verificação de segredos e Dependency Review sem assentos pagos, enquanto **repositórios privados e internos** exigem licenças ativas de **GitHub Code Security** ou **GitHub Secret Protection** por committer ativo em 90 dias. Observe também que **recursos exclusivos de nível corporativo**, como Enterprise Security Overview e conjuntos de regras personalizados de governança corporativa, ainda exigem planos de licenciamento corporativo.
:::

## Comparando GitHub Enterprise Cloud (GHEC) e GitHub Enterprise Server (GHES)

Embora tanto o GHEC quanto o GHES compartilhem os mesmos fluxos principais de CodeQL, Secret Protection e Dependabot, ambientes GHES auto-hospedados introduzem dependências operacionais que mudam a forma como administradores implantam e mantêm recursos de segurança.

| Capacidade operacional | GitHub Enterprise Cloud (GHEC) | GitHub Enterprise Server (GHES) |
|---|---|---|
| **Hospedagem de runners do Actions** | Runners padrão e maiores hospedados no GitHub disponíveis imediatamente | Runners auto-hospedados do Actions precisam ser provisionados e dimensionados para RAM/CPU do CodeQL |
| **Atualizações da CLI e consultas CodeQL** | Automáticas via `github/codeql-action` e default setup | Exige sincronização periódica do pacote da action CodeQL ou envio offline em redes isoladas (air-gapped) |
| **GitHub Advisory Database** | Sincronização ao vivo automaticamente | Sincroniza via **GitHub Connect**; appliances totalmente isolados exigem importação manual de pacotes de avisos |
| **Recursos baseados em IA (Copilot Autofix, detecção de segredos por IA)** | Disponíveis nativamente pelos serviços em nuvem do GitHub (quando habilitados por política) | Exigem versão suportada do GHES e conectividade em nuvem / políticas de integração Copilot; indisponíveis em appliances offline estritamente isolados |
| **SKUs modulares autônomos** | GitHub Code Security e Secret Protection disponíveis de forma independente | Suportados em releases recentes do GHES (3.17+); versões anteriores do GHES usam licenciamento unificado do GHAS |
| **Verificações de validade de parceiros na verificação de segredos** | Habilitadas diretamente via HTTPS | Exigem conectividade de saída (ou GitHub Connect / regras de proxy) para alcançar endpoints externos de verificação de parceiros |

No **GHES**, o planejamento de capacidade é a maior restrição da implantação. Habilitar o default setup do CodeQL em 500 repositórios simultaneamente sem provisionar runners auto-hospedados do Actions suficientes enfileira builds por horas. Os administradores escalonam a implantação em lotes de organizações, dimensionam runners auto-hospedados com RAM suficiente (ao menos 16 GB a 32 GB para grandes monorepos C++ ou Java) e fazem pré-cache do pacote CodeQL nas imagens de runners ou em registros internos de pacotes quando o acesso de saída à internet é restrito.

:::warning GHES isolado da rede e recursos dependentes de nuvem
Em uma implantação GHES isolada ou air-gapped sem conexão HTTPS de saída para o GitHub.com, a sincronização automática do **GitHub Connect**, as **verificações de validade de parceiros** ao vivo para verificação de segredos e os serviços em nuvem do **Copilot Autofix** não conseguem alcançar endpoints externos. Planeje agendas manuais de sincronização de pacotes CodeQL e do Advisory Database e conte com análise determinística do CodeQL e guias internos de remediação em appliances isolados.
:::

## Acompanhando a cobertura da implantação com o Security Overview

Durante uma implantação em organização ou empresa, o **Security Overview** atua como o painel central de controle. Em **Organization > Security > Overview** (ou **Enterprise > Code Security**), Security Managers inspecionam quatro visualizações principais:

- **Visão de cobertura (Coverage view)**: Mostra quais repositórios possuem Code Security (default ou advanced setup do CodeQL), Secret Protection, Push Protection, alertas do Dependabot e Dependency Review habilitados versus desabilitados.
- **Visão de risco (Risk view)**: Exibe contagens de alertas abertos em todos os três pilares (`Code scanning`, `Secret scanning`, `Dependabot`) filtráveis por equipe, visibilidade do repositório, severidade ou idade do alerta.
- **Visões de alertas (Alerts views)**: Lista alertas entre repositórios para que Security Managers possam lançar **campanhas de segurança** ou identificar fraquezas sistêmicas (por exemplo, `CWE-79` em 20 repositórios de frontend).
- **Métricas / Tendências de habilitação**: Acompanha velocidade de abertura vs. fechamento de alertas, bloqueios de push-protection de segredos e taxas de contorno ao longo do tempo.

```bash
# Check organization Code Security coverage summary via GitHub CLI
gh api /orgs/acme-mfg/code-security/configurations \
  --jq '.[] | {id, name, target_type, code_scanning_default_setup, secret_scanning, secret_scanning_push_protection}'
```

:::predict Preveja antes de verificar: sua empresa tem 300 desenvolvedores fazendo commit em repositórios privados em `org-web` (onde apenas o Secret Protection está habilitado) e 100 desses mesmos desenvolvedores também fazem commit em repositórios privados em `org-core` (onde tanto o Secret Protection quanto o Code Security estão habilitados). Quantos assentos de **Secret Protection** e quantos assentos de **Code Security** são consumidos na empresa?
A empresa consome **300** assentos de Secret Protection (contando committers ativos únicos em ambas as orgs sem dupla contagem dos 100 desenvolvedores sobrepostos) e **100** assentos de Code Security (apenas os desenvolvedores que fazem commit em repositórios onde o Code Security está habilitado).
:::

Retornando à implantação global da manufatura, a equipe de plataforma habilita primeiro o **Secret Protection** em todas as 14 organizações no GHEC, escalona o default setup do **Code Security** em repositórios piloto e configura importações agendadas offline de pacotes CodeQL e Advisory Database junto com runners auto-hospedados dedicados de 32 GB do Actions para o ambiente GHES isolado de firmware.
