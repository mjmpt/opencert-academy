---
id: ghs-l-5.1
exam: github-advanced-security
lang: pt-br
title: "Mapeando fluxos de remediação com CVE, CWE e GitHub Advisory Database"
summary: "Diferencie identificadores CVE, CWE e GHSA, utilize metadados revisados do GitHub Advisory Database na triagem e coordene avisos de segurança de repositório por meio de forks privados."
---

:::brief Pós-incidente sobre avisos classificados incorretamente
Durante uma revisão trimestral de vulnerabilidades, uma equipe de segurança de aplicações recebe dois alertas no mesmo dia: um alerta do Dependabot referenciando `GHSA-jfh8-c2jp-5v3q` (`CVE-2021-44228`) em uma dependência de registro em Java e um alerta CodeQL marcado com `CWE-502` (`java/unsafe-deserialization`) em um auxiliar interno de serialização. Engenheiros juniores tentam buscar um patch CVE para o auxiliar interno e ignoram o identificador GHSA por assumirem que apenas IDs CVE importam. Separar classes de fraqueza de vulnerabilidades publicadas em pacotes alinha imediatamente ambas as frentes de remediação.
:::

## Diferenciando identificadores CVE, CWE e GHSA

Os alertas de segurança no GitHub Code Security e no Supply Chain Security dependem de três padrões de classificação complementares. Tratar esses padrões como intercambiáveis causa atrasos ao direcionar correções entre atualizações de bibliotecas e patches no código-fonte proprietário.

- **CVE (Common Vulnerabilities and Exposures)**: Identificador padronizado (como `CVE-2024-3094`) atribuído por uma CVE Numbering Authority (CNA) a uma **vulnerabilidade específica em um pacote ou produto de software publicado específico**. Alertas do Dependabot e scanners de contêineres de terceiros referenciam CVEs porque um fabricante ou mantenedor lança uma versão corrigida do pacote.
- **CWE (Common Weakness Enumeration)**: Taxonomia de **classes subjacentes de fraquezas de software** (como `CWE-89` para SQL Injection, `CWE-79` para Cross-Site Scripting ou `CWE-502` para desserialização de dados não confiáveis). As regras do CodeQL marcam alertas com IDs CWE porque o código proprietário da aplicação raramente possui um CVE público; os desenvolvedores corrigem o padrão de código diretamente em vez de atualizar um pacote upstream.
- **GHSA (GitHub Security Advisory)**: Identificador nativo do GitHub (como `GHSA-xxxx-xxxx-xxxx`) dentro do **GitHub Advisory Database**. Todo aviso de pacote rastreado pelo GitHub recebe um ID GHSA, independentemente de um CVE já ter sido emitido ou não. Muitos avisos trazem tanto um ID GHSA quanto um ID CVE mapeado, além de tags CWE que descrevem a categoria da falha.

| Identificador | Escopo | Fonte principal no GitHub | Ação típica de remediação |
|---|---|---|---|
| **CVE** | Falha específica em um artefato de terceiros ou de código aberto publicado | Alertas do Dependabot, Advisory Database | Atualizar a dependência para a versão corrigida ou aplicar solução alternativa do fabricante |
| **CWE** | Padrão geral de fraqueza de codificação entre linguagens | Alertas CodeQL, regras SARIF, metadados de avisos | Refatorar código proprietário (parametrizar consultas, validar entrada, remover sinks inseguros) |
| **GHSA** | Registro canônico de aviso no GitHub Advisory Database | Alertas do Dependabot, Repository Security Advisories | Rastrear intervalos afetados do ecossistema, versões corrigidas e contexto CVSS/EPSS |

:::exam-lens Mapeando identificadores para ferramentas do GitHub
Em questões do GH-500, uma tag **CWE** associada a código personalizado da aplicação aponta para remediação com **CodeQL / Code Security** (edições de código e Autofix). Um registro **CVE** ou **GHSA** mapeado a um manifesto ou lockfile (`pom.xml`, `package-lock.json`) aponta para **Dependabot / Supply Chain Security** (atualizações de versão e security updates).
:::

## Por dentro do GitHub Advisory Database

O **GitHub Advisory Database** agrega inteligência de vulnerabilidades do National Vulnerability Database (NVD), feeds de ecossistemas (npm, PyPI, Maven, NuGet, RubyGems, Go, Rust, Composer, Actions, Swift, Erlang e outros), avisos de repositórios publicados por mantenedores e a equipe de curadoria de segurança do GitHub.

O GitHub divide os avisos globais em dois níveis:

1. **Avisos revisados pelo GitHub (GitHub-reviewed advisories)**: Selecionados e verificados por analistas de segurança do GitHub quanto à precisão, intervalos exatos de versão semântica afetados, versões corrigidas, mapeamentos CWE e pontuações CVSS. **Apenas avisos revisados pelo GitHub geram alertas do Dependabot** em repositórios que usam o grafo de dependências. Essa curadoria impede que feeds ruidosos não verificados inundem as equipes de engenharia com alarmes falsos.
2. **Avisos não revisados (Unreviewed advisories)**: Entradas automatizadas importadas de fontes externas como o NVD (frequentemente incluindo software fora de ecossistemas de pacotes, pacotes de sistema operacional ou metadados de versão incompletos) que não concluíram a revisão dos analistas do GitHub. Eles permanecem pesquisáveis no banco global e via API para inteligência de ameaças, sem disparar alertas automáticos do Dependabot.

Cada aviso revisado expõe contexto estruturado de remediação:

- **Coordenadas de ecossistema e pacote** (por exemplo, `npm`, `maven`, `pip`, `go`) ao lado dos **intervalos exatos de versões afetadas** e da **primeira versão corrigida**.
- **Vetor e severidade CVSS** (`Critical`, `High`, `Medium`, `Low`), complementados no Dependabot pela probabilidade **EPSS (Exploit Prediction Scoring System)** e pelo contexto de **vulnerabilidade conhecida como explorada** para que as equipes priorizem falhas alcançáveis e ativamente visadas em vez de problemas teóricos de baixa probabilidade.
- **Classificação de malware**: Avisos revisados pelo GitHub também sinalizam pacotes maliciosos (frequentemente atribuídos diretamente a IDs GHSA sem aguardar um CVE tradicional) para que as equipes removam imediatamente dependências comprometidas em vez de procurar uma atualização benigna.

```bash
# Query a reviewed advisory directly with the GitHub CLI
gh api /advisories/GHSA-jfh8-c2jp-5v3q \
  --jq '{ghsa_id, cve_id, severity, cwes: [.cwes[].cwe_id], vulnerabilities: [.vulnerabilities[] | {package: .package.name, patched: .first_patched_version}]}'
```

## Fluxos de remediação ponta a ponta entre alertas e avisos

Resolver vulnerabilidades com consistência exige conectar sinais de detecção a correções coordenadas em repositórios privados e projetos de código aberto upstream.

Para **código proprietário interno e consumidores downstream**, as equipes seguem um ciclo unificado de remediação em quatro estágios:

1. **Detectar e enriquecer**: Combine alertas do CodeQL (falhas proprietárias marcadas com CWE), alertas do Dependabot (exposições de dependências por GHSA/CVE) e alertas do Secret Protection na guia **Security** do repositório e no **Security Overview** da organização.
2. **Contextualizar**: Para dependências, verifique se o pacote vulnerável está nas dependências de execução em produção ou em ferramentas apenas de desenvolvimento (`scope`), confira a probabilidade de exploração EPSS e valide se existe versão corrigida. Para descobertas CodeQL, rastreie o grafo de fluxo de dados **Show paths** da origem ao destino.
3. **Remediar**: Aplique atualizações de segurança do Dependabot (pull requests automatizados atualizando para `first_patched_version`), ou aplique Copilot Autofix / refatoração manual de código para descobertas CWE do CodeQL.
4. **Verificar e fechar**: Faça o merge assim que os testes de CI e as verificações de PR do Code Security passarem, confirmando que o alerta transiciona para `fixed` no branch padrão.

Quando sua organização **mantém um pacote de código aberto ou uma biblioteca interna compartilhada** e recebe um relato de vulnerabilidade, publicar um bug não corrigido em uma issue pública expõe usuários downstream antes que exista correção. Em vez disso, o GitHub oferece **Repository Security Advisories** e **Private Vulnerability Reporting**:

1. **Habilitar o Private Vulnerability Reporting**: Permite que pesquisadores externos enviem rascunhos estruturados de avisos em caráter privado em **Security > Advisories**, em vez de abrir issues públicas no GitHub.
2. **Colaborar em um fork privado temporário**: Os mantenedores abrem um **fork privado temporário (temporary private fork)** diretamente a partir do rascunho de aviso. Os colaboradores desenvolvem, testam e revisam o patch em privado sem vazar commits ou nomes de branches no repositório público.
3. **Solicitar um CVE (se for uma CNA autorizada)**: Os mantenedores podem solicitar um identificador CVE diretamente do GitHub (atuando como CNA) dentro do formulário do rascunho de aviso antes da divulgação.
4. **Publicar e acionar alertas downstream**: Fazer o merge do fork privado no repositório público e clicar em **Publish advisory** divulga a correção, publica o **GHSA** no GitHub Advisory Database e notifica automaticamente repositórios downstream por meio de alertas do Dependabot após a revisão do registro pelo GitHub.

:::warning Evite divulgar patches de dia zero em PRs públicos antes da coordenação do aviso
Abrir um pull request público intitulado "Fix SQL injection in auth middleware" antes de lançar uma versão corrigida ou preparar um aviso de segurança alerta invasores que monitoram fluxos públicos de commits. Use um **fork privado temporário** vinculado a um rascunho de Repository Security Advisory até que o artefato corrigido esteja pronto para lançamento.
:::

:::predict Preveja antes de verificar: um pesquisador relata uma vulnerabilidade crítica em sua biblioteca pública npm por meio do Private Vulnerability Reporting. Você cria um fork privado temporário a partir do rascunho do aviso e envia uma correção por push. Forks públicos do repositório ou colaboradores externos não convidados conseguem ver seus commits nesse fork privado temporário?
**Não.** Um fork privado temporário fica visível apenas para administradores do repositório, Security Managers com permissões de aviso e colaboradores explicitamente convidados para aquele rascunho de aviso. Seus commits permanecem isolados de forks públicos e feeds de commits até que você faça o merge e publique o aviso.
:::

Retornando ao pós-incidente da revisão trimestral, a equipe direciona `GHSA-jfh8-c2jp-5v3q` (`CVE-2021-44228`) para um PR de atualização de segurança do Dependabot usando a versão corrigida do aviso revisado pelo GitHub, e atribui o alerta CodeQL `CWE-502` à equipe de backend para substituir a desserialização insegura em Java por listas estritas de permissão de tipos.
