---
id: ghc-l-1.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-1.1
lang: pt-br
title: Princípios de IA responsável, riscos e limitações da IA generativa
summary: Aplique os princípios de IA responsável da Microsoft e do GitHub enquanto reconhece alucinações, viés, limites de contexto e não determinismo
  em ferramentas de IA generativa.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/responsible-use/inline-suggestions
  title: 'Application card: GitHub Copilot inline suggestions (GitHub Docs)'
  checked: 2026-12-18
  expect:
  - fairness
  - reliability and safety
  - hallucination
- url: https://learn.microsoft.com/en-us/training/modules/responsible-ai-with-github-copilot/
  title: Responsible AI with GitHub Copilot (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - six principles of responsible ai
  - mitigate ai risks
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
Um diretor de engenharia de uma empresa de software para saúde pede à sua equipe de plataforma para avaliar o GitHub Copilot antes de habilitá-lo para 120 desenvolvedores. Durante um piloto de duas semanas, um engenheiro de backend aceita uma sugestão inline que chama um auxiliar de criptografia obsoleto, e outro desenvolvedor recebe no chat uma resposta que referencia uma flag de configuração inexistente na biblioteca cliente HTTP do projeto. A liderança quer um documento claro de políticas explicando por que um assistente de codificação comete erros plausíveis e quais princípios de IA responsável governam sua implantação.
:::

## O que você precisa saber

### Os seis princípios de IA responsável

O GitHub segue os seis princípios centrais da Microsoft para IA responsável, incorporados ao Responsible AI Standard e operacionalizados por meio de Application Cards públicos para inline suggestions, chat e agentes. No exame GH-300, você precisa conectar cada princípio a práticas concretas de engenharia em vez de tratá-los como slogans abstratos de ética.

- **Equidade (Fairness)**: Os sistemas de IA devem tratar todas as pessoas de forma justa e evitar amplificar vieses presentes nos corpora públicos de treinamento. Em equipes de software, isso significa evitar comentários, nomes de variáveis ou fixtures de teste tendenciosos, além de verificar lógicas voltadas ao usuário, como regras de validação, contra discriminação não intencional.
- **Confiabilidade e segurança (Reliability and safety)**: Os sistemas devem operar de forma confiável dentro de seus limites pretendidos e falhar com segurança quando houver incerteza. Como modelos generativos preveem tokens prováveis em vez de executar provas formais, as equipes combinam a saída do Copilot com compiladores determinísticos, linters e suítes de testes.
- **Privacidade e segurança da informação (Privacy and security)**: Código-fonte sensível, credenciais e dados pessoais devem permanecer protegidos entre prompts e respostas. O Copilot aplica filtros e controles de retenção por nível de plano, enquanto as equipes os reforçam com exclusões de conteúdo e secret scanning.
- **Inclusividade (Inclusiveness)**: As ferramentas devem atender a desenvolvedores diversos, fluxos de trabalho variados e necessidades de acessibilidade. Os desenvolvedores ainda devem auditar marcações de interface e mensagens de erro geradas segundo padrões de acessibilidade como WCAG, em vez de presumir que o código gerado seja acessível por padrão.
- **Transparência (Transparency)**: Os usuários devem saber como a ferramenta funciona, quais são seus limites e quando a IA contribuiu para um artefato. O GitHub publica Application Cards documentando usos pretendidos, comportamento do modelo e métricas de avaliação, e as organizações mantêm normas claras de divulgação em pull requests.
- **Responsabilização (Accountability)**: As pessoas continuam responsáveis por cada linha enviada para produção. O GitHub Copilot é um assistente, não um proprietário jurídico ou técnico autônomo, portanto revisores humanos e code owners assinam e aprovam as alterações.

### Principais riscos e limitações da IA generativa

Os modelos de linguagem grandes (LLMs) que alimentam o GitHub Copilot aprendem padrões estatísticos a partir de vastos corpora de texto e código públicos. Eles não raciocinam sobre o estado em tempo de execução ao vivo, a menos que um agente execute explicitamente ferramentas no seu ambiente, e mesmo assim a geração subjacente de texto permanece probabilística.

- **Alucinações**: Um LLM pode produzir código, nomes de pacotes, flags de CLI ou métodos de API que soam sintaticamente idiomáticos, mas não existem. Um nome de pacote alucinado é especialmente perigoso porque um invasor pode registrar esse nome em um registro público (um padrão de cadeia de suprimentos conhecido como slopsquatting).
- **Não determinismo**: Enviar exatamente o mesmo prompt duas vezes pode gerar implementações, nomes de variáveis ou tratamentos de casos extremos diferentes. As equipes não podem depender do Copilot para produzir resultados idênticos sem verificações determinísticas e restrições explícitas.
- **Limites da janela de contexto**: Cada modelo tem uma capacidade fixa de tokens que armazena instruções do sistema, definições de ferramentas, arquivos abertos e histórico da conversa. Quando arquivos críticos ficam fora da janela de contexto ativa, o Copilot preenche lacunas com suposições gerais em vez de usar suas regras internas de domínio.
- **Corte de dados de treinamento e obsolescência**: Os modelos refletem padrões vistos até a data de corte do treinamento e tutoriais antigos amplamente difundidos. Sem documentação atual ou exemplos do repositório no contexto, o Copilot pode sugerir assinaturas de bibliotecas desatualizadas, primitivas criptográficas obsoletas ou sintaxe legada.
- **Viés e variação de qualidade entre linguagens**: Linguagens com repositórios públicos massivos (Python, JavaScript, TypeScript, Go, C#, C++, Ruby) rendem conclusões mais fortes do que linguagens de nicho, proprietárias ou com poucos recursos públicos. Comentários de código e exemplos de treinamento também podem refletir hábitos inseguros comuns em fóruns públicos, como desativar a verificação TLS em demonstrações rápidas.

| Limitação | O que acontece na prática | Impacto na engenharia | Controle técnico principal |
| --- | --- | --- | --- |
| Alucinação | Modelo inventa um método ou nome de pacote | Builds quebrados ou risco na cadeia de suprimentos | Verificação de pacotes e checagens de compilador |
| Não determinismo | Mesmo prompt retorna implementações variadas | Padrões inconsistentes entre módulos | Custom instructions e linters automatizados |
| Limite de contexto | Modelo ignora arquivos do repositório não referenciados | Chamadas erradas a auxiliares ou lógica duplicada | Indexação do workspace, Spaces e contexto explícito |
| Viés de treinamento | Modelo reproduz padrões inseguros de fóruns | Padrões fracos como `verify=False` ou concatenação SQL | Varredura com CodeQL e revisão por pares obrigatória |
| Assimetria de linguagem | Frameworks raros recebem sugestões frágeis | Maior taxa de erro em stacks especializadas | Exemplos few-shot extraídos da documentação local |

## Como funciona na prática

Ao elaborar um documento de políticas para a equipe, comece mapeando os recursos do Copilot para os riscos conhecidos usando os Application Cards do GitHub e proteções no repositório. Primeiro, documente um checklist rápido de verificação que os desenvolvedores executam antes de confiar em qualquer conclusão ou trecho de chat não trivial. Segundo, configure proteções no nível do repositório para que verificações automatizadas capturem as classes de defeitos que LLMs costumam introduzir.

Por exemplo, se o Copilot sugerir um cliente HTTP de saída ou a instalação de uma dependência durante uma sessão de codificação, verifique o símbolo e o pacote antes de fazer commit:

```sh
# 1. Confirm a suggested Python package exists and inspect its metadata before installing
python3 -m pip index versions requests

# 2. Verify a suggested Node dependency in the lockfile and run an audit
npm info express version
npm audit --audit-level=high
```

Combine verificações locais com automação no nível do repositório para que sugestões de IA não validadas não passem por uma revisão apressada. Adicione uma nota enxuta em `.github/copilot-instructions.md` para direcionar sugestões para longe de padrões obsoletos e exija verificações de status no CI (testes unitários, linter e CodeQL) por meio de rulesets de branch:

```markdown
# .github/copilot-instructions.md
- Use parameterized SQL queries only; never concatenate user input into query strings.
- Use TLS 1.2 or higher and never disable certificate verification in HTTP clients.
- Prefer standard library modules already listed in requirements.txt before proposing new packages.
```

Como custom instructions funcionam como orientação e não como imposição rígida, trate-as como contexto direcionador e confie nos portões de CI como limite obrigatório.

### Transformar princípios em evidências para a revisão

Um resumo de políticas só é útil quando a equipe consegue aplicá-lo a uma sugestão real. Para a função auxiliar de criptografia do piloto, confiabilidade e segurança significam verificar a documentação atual da biblioteca e a versão compatível com o repositório antes de aceitar a chamada. Responsabilização significa que o engenheiro que envia a alteração consegue explicar o primitivo escolhido e identificar o teste que cobre seu uso. Transparência significa que os revisores conseguem ver que a sugestão foi examinada e entender qualquer limitação ou premissa que o código deixe em aberto. Uma explicação fluente do modelo não comprova que a função auxiliar é segura ou atual.

Para a opção inexistente do cliente HTTP, separe três causas possíveis em vez de tratar todo erro como a mesma falha. O símbolo pode ser uma alucinação, porque o modelo gerou um nome plausível. Pode estar desatualizado porque exemplos de treinamento conhecidos usam uma versão anterior do pacote. Ou pode ser válido em outra biblioteca, mas incorreto para a dependência deste repositório. Verifique a versão instalada, o arquivo de bloqueio e a documentação do fornecedor. Se o símbolo não estiver na interface compatível, rejeite a sugestão e adicione um teste específico que falhe quando o comportamento estiver ausente. Essa revisão apoia diretamente a confiabilidade e evita introduzir uma dependência apenas para compilar código inventado.

O contexto também é uma fonte de incerteza. Um prompt que omite um wrapper interno, um modelo de ameaças ou uma regra de compatibilidade favorece uma resposta genérica. Adicione os arquivos relevantes ou uma descrição concisa e não sensível do requisito; em seguida, verifique se a resposta segue o contrato local. Não cole credenciais nem informações de clientes para tornar o contexto mais completo. Se a fonte necessária não puder ser compartilhada com a ferramenta, o engenheiro pode examiná-la separadamente e usar o assistente apenas para obter uma explicação geral.

Um registro prático do piloto deve documentar o recurso usado, o risco observado, a revisão humana realizada e o controle final. Não use a taxa de aceitação como substituto da qualidade. Uma sugestão rejeitada após a identificação de uma opção inexistente pode representar um resultado de segurança bem-sucedido. Compare defeitos que chegaram à produção, cobertura de testes de limites relevantes e achados dos revisores, lembrando que essas medidas orientam a implementação, mas não provam que o modelo seja seguro em todos os contextos.

:::predict Evidência: a sugestão do piloto chama uma função auxiliar de criptografia obsoleta, e a resposta do chat cita uma opção de cliente HTTP ausente na versão instalada da biblioteca do repositório. Qual ação de revisão trata melhor os dois riscos antes da mesclagem?
Resposta: verifique a API de criptografia e a opção em relação à versão fixada da dependência e à documentação atual; depois, adicione testes determinísticos e revisão humana em vez de confiar em uma saída fluente.
:::

:::warning Armadilhas comuns
- **Tratar código fluente como código verificado**: Saídas sintaticamente limpas com comentários convincentes ainda podem conter erros off-by-one, condições de corrida ou flags inventadas. Sempre compile e execute os testes.
- **Instalar pacotes sugeridos sem conferir**: Aceitar uma importação de terceiros desconhecida vinda do chat sem verificar o lockfile ou os metadados do registro expõe o build a dependency confusion ou pacotes maliciosos.
- **Presumir que o modelo conhece seu ambiente de execução**: A menos que o Copilot opere em um workspace com contexto atualizado ou execute uma checagem em uma ferramenta aprovada, ele infere versões de bibliotecas a partir de padrões prévios de treinamento.
- **Ignorar a assimetria entre linguagens e frameworks**: Confiar em prompts zero-shot para linguagens legadas ou específicas de domínio sem fornecer exemplos locais leva a erros sutis de sintaxe ou semântica.
- **Desconsiderar o não determinismo nas revisões**: Presumir que, como o Copilot passou em uma tarefa ontem com um prompt, um colega executando o mesmo prompt hoje obterá postura de segurança idêntica.
:::

:::exam-lens Foco do exame
- Identificar os seis princípios de IA responsável da Microsoft e do GitHub (equidade, confiabilidade e segurança, privacidade e segurança da informação, inclusividade, transparência e responsabilização) e associar cada um a um cenário operacional.
- Distinguir alucinações (APIs, flags ou pacotes inventados) de viés dos dados de treinamento (reprodução de expressões inseguras comuns) e limites da janela de contexto (omissão de arquivos relevantes do repositório).
- Reconhecer por que o não determinismo e padrões de treinamento desatualizados exigem validação determinística em vez de confiança na segurança aparente do modelo.
- Conhecer o papel dos Application Cards do GitHub na entrega de transparência sobre usos pretendidos, capacidades e limitações entre inline suggestions, chat e agentes.
:::

## Resumo

- O GitHub Copilot operacionaliza os seis princípios de IA responsável da Microsoft: equidade, confiabilidade e segurança, privacidade e segurança da informação, inclusividade, transparência e responsabilização.
- Modelos de IA generativa preveem tokens prováveis em vez de verificar a verdade, gerando riscos de alucinações, saída não determinística e padrões desatualizados.
- Os limites da janela de contexto e a cobertura desigual de treinamento entre linguagens de programação afetam diretamente a precisão das sugestões.
- Custom instructions ajudam a orientar a geração, enquanto compiladores, auditorias de dependências, análise estática e revisão humana continuam sendo controles essenciais.
