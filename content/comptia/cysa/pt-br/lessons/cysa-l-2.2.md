---
id: cysa-l-2.2
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.2
lang: pt-br
title: Análise das saídas de ferramentas de avaliação de vulnerabilidades
summary: Como interpretar resultados de scanners de rede, aplicações web, postura na nuvem e depuradores, separando achados verdadeiros de falsos
  positivos.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)
  checked: 2026-11-23
  expect:
  - technical guide to information security testing
- url: https://csrc.nist.gov/glossary/term/false_positive
  title: False positive (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - false positive
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10 (OWASP)
  checked: 2026-11-23
  expect:
  - web application security risks
- url: https://www.first.org/cvss/
  title: Common Vulnerability Scoring System (FIRST)
  checked: 2026-11-23
  expect:
  - common vulnerability scoring system
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Um relatório de scanner para os servidores web lista um achado “Crítico”, uma versão antiga de TLS habilitada, uma observação “Informativa” sobre um banner e outras 214 linhas. O responsável pelo sistema responde ao chamado: “Sua ferramenta está errada. Removemos esse módulo no mês passado.” Parte do trabalho é ler relatórios criticamente: quais campos importam, como interpretar um vetor CVSS, como decidir se um achado é real e como explicar o problema para que o responsável possa corrigi-lo.
:::

## O que você precisa saber

### Estrutura de um achado

A maioria dos relatórios de scanner inclui os mesmos campos, embora com rótulos diferentes:

- **ID e nome do plugin ou da verificação.**
- **Identificador CVE**, quando existe, com link para uma descrição pública.
- **Ativo afetado**, porta e protocolo.
- **Severidade**, geralmente calculada a partir do CVSS.
- **Evidência:** a resposta, string de versão ou valor de registro que acionou a verificação.
- **Solução** e referências.
- **Primeira e última observação** e status, como novo, aberto ou corrigido.

O campo de evidência resolve muitas divergências. Uma verificação baseada em banner que lê `Server: Apache/2.4.49` prova somente o conteúdo do banner. Uma verificação autenticada que lê a versão do pacote instalado fornece evidência melhor.

### Interpretação do CVSS

O Common Vulnerability Scoring System, mantido pela FIRST, atribui uma severidade numérica de 0.0 a 10.0 com base em características mensuráveis. As métricas Base descrevem a falha. Na versão 3.1, são:

| Métrica | Valores | Significado |
| --- | --- | --- |
| Attack Vector (AV) | Network, Adjacent, Local, Physical | Como o invasor alcança a falha |
| Attack Complexity (AC) | Low, High | Condições fora do controle do invasor |
| Privileges Required (PR) | None, Low, High | Acesso necessário antes do ataque |
| User Interaction (UI) | None, Required | Se a vítima precisa agir |
| Scope (S) | Unchanged, Changed | Se o impacto ultrapassa um limite de segurança |
| Confidentiality, Integrity, Availability (C, I, A) | None, Low, High | Impacto em cada dimensão |

Faixas de severidade para v3.x: None 0.0, Low de 0.1 a 3.9, Medium de 4.0 a 6.9, High de 7.0 a 8.9, Critical de 9.0 a 10.0.

Uma string de vetor reúne os valores. Por exemplo:

```text
CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H   base score 9.8 (Critical)
```

Leia assim: acessível pela rede, baixa complexidade, sem privilégios, sem ação do usuário, escopo inalterado e alto impacto em confidencialidade, integridade e disponibilidade. É uma falha remota, sem autenticação, que permite comprometimento total. Compare com:

```text
CVSS:3.1/AV:L/AC:L/PR:L/UI:N/S:U/C:H/I:H/A:H   base score 7.8 (High)
```

Esse caso exige acesso local e poucos privilégios antes do ataque. O impacto é o mesmo, mas a urgência é menor em um servidor sem acesso local por usuários.

A FIRST também publicou o CVSS v4.0, que adiciona métricas como Attack Requirements, separa impactos no sistema vulnerável dos impactos em sistemas subsequentes e permite modificadores de ameaça e ambiente. Scanners podem informar pontuações v3.1 ou v4.0. Confira qual versão está sendo usada.

CVSS Base descreve severidade, não risco. Métricas Temporal (v3.1) ou Threat (v4.0) acrescentam maturidade de exploração. Métricas Environmental permitem ajustes conforme os controles e o valor dos ativos da organização.

### Resultados verdadeiros e falsos

| Resultado do scanner | Realidade | Nome |
| --- | --- | --- |
| Vulnerável | Vulnerável | Verdadeiro positivo |
| Vulnerável | Não vulnerável | Falso positivo |
| Não vulnerável | Vulnerável | Falso negativo |
| Não vulnerável | Não vulnerável | Verdadeiro negativo |

O glossário do NIST define falso positivo como um alerta que indica incorretamente que uma atividade maliciosa está ocorrendo. Em varreduras, significa um achado para um problema inexistente. Falsos negativos são mais perigosos porque não levam a uma investigação. Causas comuns de falsos positivos: patches retroportados, em que o fabricante corrige uma falha sem alterar o número da versão, verificações baseadas somente em banner, hospedagem compartilhada e serviços removidos que ainda respondem. Causas de falsos negativos: falha de credenciais, filtragem de rede, software não suportado e plugins de scanner desatualizados.

### Validação

Valide um achado antes de escalá-lo:

1. Confira a evidência e a lógica da verificação.
2. Reproduza o resultado com outro método, como um comando manual ou outra ferramenta.
3. Consulte o aviso do fabricante sobre patches retroportados.
4. Teste a explorabilidade somente dentro das regras de engajamento.
5. Registre a conclusão, incluindo “falso positivo” e as provas, para que a próxima varredura não gere o mesmo alerta.

### Correlação de achados

Agrupe achados pela causa raiz. Quatrocentos achados de “patch ausente” podem corresponder a apenas três imagens-base desatualizadas. Compare varreduras para ver tendências. Uma vulnerabilidade que reaparece após a correção indica que o pipeline de build pode estar implantando novamente a imagem antiga.

## Como funciona na prática

Analise o achado contestado sobre TLS.

**1. Leia a evidência.**

```text
Plugin: TLS Version 1.0 Protocol Detection
Host: 10.20.7.31   Port: 443/tcp
Evidence:
  TLSv1 is enabled and the server supports at least one cipher.
Severity: High (CVSS v3.1 base 6.5, vector CVSS:3.1/AV:N/AC:H/PR:N/UI:N/S:U/C:H/I:H/A:N)
```

**2. Reproduza de forma independente.**

```text
$ openssl s_client -connect 10.20.7.31:443 -tls1 </dev/null 2>&1 | grep -E "Protocol|Cipher|alert"
New, TLSv1.0, Cipher is ECDHE-RSA-AES256-SHA
Protocol  : TLSv1
```

O handshake foi concluído com TLS 1.0, portanto o achado é verdadeiro. O responsável pelo sistema removeu um módulo da aplicação, o que não tinha relação com o problema.

**3. Corrija e explique.** A correção é uma configuração do servidor, por exemplo `ssl_protocols TLSv1.2 TLSv1.3;` no nginx, ou a configuração equivalente no balanceador de carga. Depois, execute outra varredura para confirmar.

**4. Exemplo de falso positivo.**

```text
Plugin: Apache 2.4.49 Path Traversal (CVE-2021-41773)
Evidence: Server banner: Apache/2.4.49 (Ubuntu)
```

O Apache instalado informa uma string de versão, mas a distribuição retroportou as correções. Consulte o changelog do pacote:

```text
$ apt changelog apache2 | grep -m1 -i CVE-2021-41773
  * SECURITY UPDATE: path traversal ... CVE-2021-41773
```

O fabricante corrigiu esse pacote e o banner é enganoso. Marque o achado como falso positivo, anexe as evidências e configure o plugin para usar verificações autenticadas dos pacotes.

**5. Interprete a pontuação no contexto.** Um 9.8 em uma máquina interna de teste sem dados é menos urgente que um 6.5 no gateway de pagamentos. As pontuações iniciam a conversa. A priorização, assunto da próxima lição, conclui a análise.

### Comparação de rótulos de severidade

Produtos diferentes atribuem nomes diferentes às faixas CVSS, e alguns acrescentam uma pontuação de prioridade própria. Não compare números de ferramentas diferentes sem verificar o significado de cada um.

:::predict Um scanner classifica como vulnerável uma versão antiga de pacote, mas o changelog da distribuição registra um backport de segurança. Quais evidências devem sustentar o encerramento da constatação?
O banner da versão, sozinho, não basta para decidir. Confirme o pacote instalado e a compilação exata da distribuição no host afetado; depois associe a entrada do changelog do fornecedor à vulnerabilidade relevante e à revisão corrigida do pacote. Verifique o método de detecção do plugin do scanner e se ele se baseou apenas em um banner. Se for seguro, use uma consulta independente e somente de leitura ao pacote ou evidências de scanner autenticado. Registre na constatação o host, a compilação observada, a referência do fornecedor, a data da verificação e o raciocínio. Marque como falso positivo somente quando as evidências estabelecerem que essa compilação instalada contém a correção. Se não for possível verificar o pacote ou as credenciais falharem, mantenha o resultado sem resolução e providencie uma verificação confiável. Uma pontuação alta não substitui a validação, e o encerramento deve continuar reproduzível na próxima varredura.
:::

:::warning Erros comuns
- **Tratar o rótulo de severidade como risco.** Severidade é um dos fatores. O valor do ativo, a exposição e a exploração também importam.
- **Aceitar resultados baseados em banner como prova.** Confira a versão do pacote ou execute um teste seguro.
- **Marcar falsos positivos sem evidências.** O achado vai voltar e ninguém saberá por que foi encerrado.
- **Ignorar falsos negativos.** Um resultado limpo com autenticação malsucedida não é limpo.
- **Misturar versões CVSS.** Uma pontuação v2 e uma v3.1 para a mesma CVE são diferentes.
- **Contar achados em vez de corrigir causas.** Um template ruim pode gerar centenas de linhas.
:::

:::exam-lens Foco do exame
- Interprete um vetor ou pontuação CVSS e explique o que indica sobre a urgência.
- Diferencie verdadeiros e falsos positivos e negativos e explique como confirmá-los.
- Leia uma entrada de scanner e decida se as evidências são suficientes.
- Explique por que as pontuações variam entre ferramentas e versões.
- Identifique a causa raiz de vários achados semelhantes.
:::

## Resumo

- Relatórios de scanner combinam evidências e alegações. Leia primeiro o campo de evidência.
- CVSS Base descreve a severidade técnica; a string do vetor mostra como o ataque funciona.
- Falsos positivos desperdiçam tempo. Falsos negativos ocultam riscos. Valide ambos.
- Registre os resultados da validação para evitar alertas repetidos.
- Agrupe achados por causa raiz e priorize conforme o contexto.
