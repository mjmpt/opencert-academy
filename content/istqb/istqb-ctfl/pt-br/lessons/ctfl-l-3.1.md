---
id: ctfl-l-3.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-3.1]
lang: pt-br
title: "Fundamentos do teste estático: produtos de trabalho, valor e contraste com teste dinâmico"
summary: "Reconheça quais produtos de trabalho se adequam a revisões manuais e à análise estática automatizada, explique o valor econômico e de qualidade do teste estático e diferencie teste estático de teste dinâmico no exame ISTQB CTFL v4.0."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Visão Geral Certified Tester Foundation Level (CTFL) v4.0 (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Static Testing
  - url: https://owasp.org/www-community/Source_Code_Analysis_Tools
    title: "Ferramentas de Análise de Código-Fonte (OWASP)"
    checked: '2026-12-30'
    expect:
      - static analysis
      - source code
      - false positive
  - url: https://owasp.org/www-community/Vulnerability_Scanning_Tools
    title: "Ferramentas de Varredura de Vulnerabilidades (OWASP)"
    checked: '2026-12-30'
    expect:
      - dynamic
      - automated
      - vulnerabilities
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Um defeito de regra fiscal encontrado antes de existir uma única linha de código
Durante o refinamento da sprint para uma plataforma regional de faturamento, um testador lê o rascunho de uma história de usuário sobre arredondamento de imposto sobre valor agregado. Um parágrafo determina arredondar meio para cima por item de linha; uma nota de rodapé especifica arredondamento bancário (meio para o par) no total da fatura. Ninguém escreveu código da aplicação nem montou ambiente de teste ainda. Detectar essa contradição durante o refinamento do backlog custa quinze minutos de conversa em vez de dias depurando diferenças de centavos contestadas em milhares de faturas em produção.
:::

## O que define o teste estático

O teste estático avalia um produto de trabalho de software sem executar o software em teste. Em vez de fornecer entradas e observar saídas em tempo de execução, as equipes inspecionam os artefatos diretamente por meio de duas abordagens complementares: exame manual (revisões) e avaliação apoiada por ferramentas (análise estática).

Revisões manuais dependem do julgamento humano para avaliar clareza, exatidão, completude, consistência, legibilidade e testabilidade. A análise estática apoia-se em ferramentas automatizadas que interpretam artefatos estruturados como código-fonte, modelos de infraestrutura, esquemas de API ou modelos formais contra conjuntos de regras. Corretores ortográficos e analisadores de legibilidade também pertencem à análise estática porque examinam automaticamente a estrutura do documento sem executar um programa.

O teste estático apoia tanto a **verificação** (conferir se o produto de trabalho está em conformidade com requisitos e padrões especificados) quanto a **validação** (conferir se o produto de trabalho atende às necessidades reais das partes interessadas). Testadores frequentemente juntam-se a *product owners*, analistas de negócio e desenvolvedores durante mapeamento de exemplos, redação colaborativa de histórias e refinamento de backlog para verificar se os itens cumprem a Definição de Pronto da equipe e trazem critérios de aceite testáveis antes de iniciar a codificação.

Em pipelines modernos de entrega, a análise estática roda automaticamente em fluxos de integração contínua (CI) a cada *pull request*. As equipes configuram *linters*, verificadores de tipo, analisadores de complexidade e scanners de teste estático de segurança de aplicações (SAST) para sinalizar defeitos, problemas de manutenibilidade e fragilidades de segurança imediatamente ao enviar o código.

## Produtos de trabalho examináveis por teste estático (FL-3.1.1)

Quase qualquer produto de trabalho legível pode passar por teste estático, embora revisões manuais e análise estática automatizada imponham pré-requisitos diferentes ao formato do artefato. Revisões aplicam-se a praticamente qualquer artefato que um ser humano consiga ler e interpretar. A análise estática exige uma estrutura formal ou sintaxe que regras de software consigam analisar de modo confiável.

| Produto de trabalho | Adequado para revisão manual? | Adequado para análise estática? | Defeitos típicos encontrados |
|---|---|---|---|
| Especificações de requisitos e histórias de usuário | Sim | Limitado (legibilidade, ortografia, regras de formato) | Ambiguidades, contradições, critérios de aceite ausentes, afirmações não testáveis |
| Código-fonte e código de testes de unidade | Sim | Sim (*linters*, SAST, verificadores de tipo) | Variáveis não declaradas, código inalcançável, alta complexidade, pontos de injeção |
| Modelos de arquitetura e design | Sim | Sim (se expressos em sintaxe formal de modelagem) | Modularização ruim, esquemas de dados ineficientes, contratos de interface quebrados |
| Planos de teste, casos de teste e *charters* de teste | Sim | Limitado (conformidade de modelo, gramática) | Cobertura ausente da base de teste, resultados esperados pouco claros, casos duplicados |
| Itens de backlog de produto e contratos | Sim | Limitado (ortografia, *linting* estrutural) | Lacunas de escopo, obrigações legais ou de SLA conflitantes, premissas irreais |
| Executáveis compilados de terceiros | Não (difícil de interpretar) | Geralmente não (frequentemente proibido por termos legais ou de licença) | Não são alvos apropriados para teste estático padrão |
| Cargas criptografadas brutas ou binários opacos | Não | Não | Carecem de legibilidade humana e análise estrutural permitida |

Quando uma questão de exame perguntar se um documento específico pode ser testado estaticamente, aplique um filtro de duas partes. Primeiro: uma parte interessada qualificada consegue lê-lo e avaliá-lo? Se sim, é revisável. Segundo: ele segue uma sintaxe formal que um analisador pode inspecionar legalmente? Se sim, a análise estática também se aplica. Executáveis opacos de terceiros falham nos dois testes porque humanos não conseguem lê-los com facilidade e contratos de licença costumam proibir engenharia reversa ou inspeção por ferramentas.

:::predict Uma equipe herda um SDK de pagamento de terceiros sem manutenção, distribuído apenas como biblioteca binária assinada com um contrato de licença de usuário final rigoroso que proíbe descompilação. Qual técnica de teste estático deve ser aplicada ao próprio SDK?
Nem revisão manual nem análise estática são apropriadas para o binário de terceiros em si. Revisores humanos não conseguem interpretar código de máquina compilado de forma confiável, e os termos legais vedam descompilar ou analisar o binário. Em vez disso, a equipe deve testar estaticamente seu próprio código *wrapper* e contratos de integração, aplicando testes dinâmicos (como testes de integração e contrato de API) contra o SDK em tempo de execução.
:::

## O valor prático do teste estático (FL-3.1.2)

Equipes às vezes hesitam em agendar revisões formais ou manter regras de análise estática porque essas atividades consomem horas visíveis de engenharia logo no início. Ainda assim, em projetos reais, o teste estático costuma gerar economia líquida substancial em cronograma, contagem de defeitos e esforço de manutenção.

Cinco benefícios centrais explicam por que o teste estático recompensa o investimento:

1. **Detecção precoce de defeitos no SDLC**: Revisões capturam requisitos falhos, projetos defeituosos e critérios de aceite vagos muito antes da existência do código. Isso aplica diretamente o princípio fundamental do teste antecipado, impedindo que defeitos se propaguem para a implementação e para artefatos de teste posteriores.
2. **Detecção de defeitos invisíveis ao teste dinâmico**: Executar um programa não expõe defeitos dentro de documentos não executáveis como contratos ou diagramas de arquitetura. Mesmo em código executável, testes dinâmicos têm dificuldade para notar ramos mortos ou inalcançáveis, desvios de padrões de codificação ou padrões arquiteturais que não foram implementados como planejado.
3. **Avaliação da qualidade e aumento da confiança**: Partes interessadas revisam especificações para confirmar que o texto reflete o que os usuários realmente precisam, e não apenas suposições. Passar por verificações estáticas limpas aumenta a confiança tanto nos requisitos quanto no código antes de reservar ambientes caros de sistema.
4. **Entendimento compartilhado e comunicação mais forte**: Envolver diversos papéis (desenvolvedores, testadores, analistas de negócio, engenheiros de operações e especialistas de segurança) nas revisões cria vocabulário comum e expõe premissas ocultas cedo.
5. **Menor custo total de projeto e menos retrabalho**: Embora executar revisões exija tempo inicial, corrigir uma ambiguidade no refinamento leva minutos comparado a reescrever serviços integrados, migrar dados corrompidos e retestar após o teste de sistema. A análise estática automatizada também encontra defeitos específicos de código mais rápido e com menos esforço do que escrever suítes dinâmicas completas.

:::warning Alertas de análise estática ainda exigem triagem humana
Ferramentas automatizadas de análise estática frequentemente relatam **falsos positivos**, sinalizando padrões de código que parecem arriscados sintaticamente embora o contexto de execução os torne seguros. Tratar cada aviso como bloqueador automático de lançamento sem triagem ensina desenvolvedores a ignorar completamente a ferramenta. As equipes devem ajustar conjuntos de regras, criar linha de base para achados legados e focar a revisão humana nas categorias de alta severidade.
:::

## Teste estático versus teste dinâmico (FL-3.1.3)

Teste estático e teste dinâmico compartilham um objetivo comum: encontrar defeitos e melhorar a qualidade do software. Eles são **complementares**, não intercambiáveis. Uma estratégia madura de qualidade combina ambos porque cada técnica se destaca em expor classes diferentes de problemas.

| Dimensão | Teste estático | Teste dinâmico |
|---|---|---|
| **Exige execução?** | Não; o produto de trabalho nunca é executado | Sim; o software precisa ser compilado, implantado ou executado |
| **Como os defeitos aparecem** | Encontra defeitos diretamente no artefato | Causa falhas; a depuração posterior localiza o defeito subjacente |
| **Escopo de artefatos** | Produtos de trabalho executáveis e não executáveis | Apenas software executável |
| **Caminhos difíceis de alcançar** | Inspeciona facilmente tratadores de erro raros e código morto | Exige entradas específicas e estados de ambiente para alcançar caminhos |
| **Características de qualidade medidas** | Qualidades sem execução (legibilidade, manutenibilidade, complexidade, conformidade a padrões) | Qualidades em tempo de execução (eficiência de desempenho, consumo de memória, concorrência real, usabilidade) |
| **Entradas principais necessárias** | Produto de trabalho, padrões, checklists, regras de análise | Build executável, ambiente de teste, dados de teste, casos de teste |

Entender o que o teste estático encontra **diretamente** versus o que o teste dinâmico revela **indiretamente** é um ponto frequente de confusão. Quando um revisor lê `if (discount > 100)` e nota uma falha lógica, identificou o próprio defeito. Quando um teste automatizado ponta a ponta aplica um cupom e recebe um total negativo na fatura, o teste observa uma **falha**. Um engenheiro precisa então depurar o sistema para rastrear essa falha de volta ao defeito responsável.

### Tipos de defeito mais fáceis ou baratos de achar estaticamente

O syllabus CTFL v4.0 destaca categorias específicas de defeitos nas quais o teste estático supera o teste dinâmico em velocidade, confiabilidade ou cobertura:

- **Defeitos de requisitos**: Contradições, ambiguidades, omissões, duplicações, imprecisões e inconsistências em histórias de usuário e especificações.
- **Defeitos de design**: Modularização pobre, forte acoplamento, dependências circulares ou estruturas de banco ineficientes visíveis em diagramas e esquemas.
- **Defeitos específicos de codificação**: Variáveis indefinidas ou não declaradas, código inalcançável, blocos de lógica duplicados e complexidade ciclomática excessiva.
- **Desvios de padrões**: Violações de convenções de nomenclatura, regras de formatação, modelos de documentação ou padrões obrigatórios de API.
- **Especificações de interface incorretas**: Contagens incompatíveis de parâmetros, tipos de dados divergentes ou ordem invertida de argumentos entre chamador e chamado.
- **Certas vulnerabilidades de segurança**: Padrões estáticos como *buffer overflows*, segredos em código-fonte, concatenação de strings em SQL ou chamadas inseguras de desserialização.
- **Lacunas de cobertura da base de teste**: Casos de teste ausentes para um critério de aceite declarado, cláusula regulatória ou condição de limite descobertos durante revisão do testware.

O teste dinâmico continua indispensável para validar o comportamento em tempo de execução sob carga realista, confirmar bloqueios de banco em tráfego concorrente, medir latência, verificar renderização em navegadores e exercitar integrações externas de terceiros nas quais o código-fonte não está disponível.

### Combinando ambos em um único fluxo

Considere um *pull request* que introduz um laço de retentativa para uma API externa de impostos. A análise estática automatizada sinaliza imediatamente um timeout fixo no código, um bloco `catch` inalcançável e uma variável de exceção não registrada em log. Um revisor humano detecta uma lacuna na especificação: a lógica de retentativa ignora cabeçalhos HTTP `429 Retry-After`. Depois de corrigido, testes dinâmicos de integração sobem uma API simulada retornando `429`, `503` e respostas lentas para confirmar que os atrasos reais de *backoff* permanecem dentro do SLA. Nenhuma das técnicas isoladamente captura os quatro defeitos com eficiência.

:::exam-lens Reconhecendo termos de teste estático versus dinâmico na CTFL v4.0
Questões de exame para **FL-3.1.1** a **FL-3.1.3** costumam descrever um defeito ou atividade e pedir sua classificação:
- Palavras-chave como *código inalcançável*, *violação de padrão de codificação*, *requisito ambíguo*, *encontrado diretamente*, *documento não executável* e *manutenibilidade* apontam para **teste estático**.
- Palavras-chave como *falha em tempo de execução*, *tempo de resposta*, *carga*, *caso de teste executado* e *exige depuração para localizar o defeito* apontam para **teste dinâmico**.
- Lembre-se de que o **teste estático detecta defeitos diretamente**, enquanto o **teste dinâmico produz falhas** que precisam ser analisadas para localizar os defeitos subjacentes.
- Lembre-se de que revisões exigem apenas interpretabilidade humana, enquanto a análise estática exige sintaxe formal e permissão legal para inspecionar o artefato.
:::

## Checklist prático para adotar teste estático

Equipes começando do zero podem introduzir teste estático em passos leves sem travar entregas:

- Ative regras automatizadas de formatação, *linting* e SAST no CI para que verificações básicas de sintaxe e segurança rodem continuamente antes de consumir tempo de revisão humana.
- Adicione uma verificação de cinco minutos nos requisitos durante o refinamento do backlog para capturar contradições, casos negativos ausentes e redações não testáveis cedo.
- Mantenha os diffs de *pull request* pequenos o suficiente para que revisores avaliem lógica e contratos de interface com atenção, em vez de apenas passar os olhos por centenas de linhas.
- Combine achados estáticos com testes dinâmicos direcionados sempre que temporização em execução, concorrência, serviços externos ou fluxos de usuário determinarem a correção.
