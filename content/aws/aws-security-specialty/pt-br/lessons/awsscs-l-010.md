---
exam: aws-security-specialty
lang: pt-br
id: awsscs-l-010
title: Prepare as pessoas, os processos e a tecnologia para a resposta
summary: Defina os responsáveis pela resposta, a autoridade para tomar decisões, os acessos e o tratamento de evidências antes
  que ocorra um evento de segurança.
---

## Cenário

Uma empresa regional de serviços de saúde habilitou o GuardDuty em suas contas de produção, mas uma descoberta recebida fora do horário comercial ficou sem tratamento por 47 minutos. O engenheiro de plantão não sabia quem podia isolar a carga de trabalho afetada, onde os logs eram retidos ou se o responsável pela aplicação podia aprovar uma interrupção. O diretor de segurança solicita um plano de resposta que possa ser usado em todas as contas e testado antes do próximo incidente.

## O que você precisa saber

### A preparação é uma capacidade planejada

A AWS organiza a resposta a incidentes em preparação, operações e atividades pós-incidente. A preparação abrange pessoas, processos e tecnologia. Esses elementos precisam funcionar em conjunto. Um alerta não é útil se ninguém for responsável por ele. Um responsável designado não pode agir se o acesso nunca foi testado. Um runbook não é seguro se pressupõe uma arquitetura que mudou. Crie a capacidade de resposta antes de um evento e verifique-a sempre que os sistemas e a equipe mudarem.

A preparação das pessoas identifica o comandante do incidente, o líder de segurança, o responsável pela carga de trabalho, o contato de comunicações e a autoridade para tomar decisões. Defina contatos principais e suplentes, regras de escalonamento e expectativas para a transferência de responsabilidade. Uma equipe pequena pode atribuir várias funções a uma só pessoa, mas o plano ainda deve especificar quais decisões exigem outro aprovador. Por exemplo, o líder de segurança pode colocar em quarentena uma instância suspeita, enquanto o responsável pelo serviço decide se deve interromper um serviço voltado aos clientes. Evite depender de um único funcionário ou de uma única caixa de correio.

A preparação dos processos descreve como um sinal se transforma em um incidente gerenciado. Ela deve definir critérios de severidade, tratamento de evidências, notificações internas, aprovações e encerramento. Um plano de incidentes não é uma lista de produtos da AWS. Ele explica quem faz o quê quando os fatos estão incompletos. Mantenha runbooks concisos para ações repetíveis e um fluxo de decisão para casos que exigem discernimento. Inclua como a equipe registra horários, conta e Região afetadas, identificadores de recursos e ações realizadas.

A preparação da tecnologia oferece visibilidade confiável e ações autorizadas. Confirme que os controles de detecção geram descobertas, que os logs necessários chegam a um destino protegido e que os responsáveis pela resposta podem consultá-los. Confirme que eles conseguem acessar as contas e ferramentas necessárias para a investigação. Use caminhos de acesso dedicados e com privilégios mínimos. Teste o método de acesso real, incluindo a assunção de funções e o escalonamento de emergência, em vez de presumir que uma política está correta só porque existe.

### A contenção deve preservar opções

O plano deve distinguir contenção de erradicação e recuperação. A contenção limita o impacto e preserva informações suficientes para entender o que aconteceu. Desabilitar uma chave de acesso exposta pode ser adequado, mas excluir uma instância possivelmente comprometida antes de coletar evidências voláteis pode destruir contexto útil. Isolamento de rede, snapshots, revogação de credenciais e interrupção de serviços têm efeitos diferentes. Adapte as ações ao tipo de incidente e registre o motivo da escolha.

A resposta na nuvem atravessa limites entre contas e Regiões. O plano deve identificar a conta central de segurança, as contas de cargas de trabalho, o arquivo de logs e os arranjos de administrador delegado. Deve explicar como os responsáveis pela resposta encontram o proprietário de uma conta e quem pode aprovar uma ação que afete a infraestrutura compartilhada. Uma equipe central pode coordenar a resposta sem ter acesso permanente amplo de gravação em todas as contas.

### Revisão após as operações

O trabalho pós-incidente transforma os resultados da resposta em mudanças. Registre o que funcionou, quais transferências de responsabilidade atrasaram e se as evidências foram suficientes. Atribua responsáveis e datas às melhorias. Um exercício que revela falta de acesso só é útil quando a lacuna é corrigida e testada novamente. Mantenha atualizadas as versões do plano e as referências à arquitetura. Trate mudanças na estrutura de contas, nos serviços e na responsabilidade das equipes como motivos para revisar o plano.

## Como funciona na prática

A empresa de saúde começa mapeando o fluxo de um alerta. A entrega de uma descoberta do GuardDuty gera um evento. A fila de segurança atribui um analista. O analista valida a descoberta, abre um registro de incidente e aciona o comandante do incidente para um caso de alta severidade. O comandante confirma o escopo com o responsável pela carga de trabalho. Uma ação de contenção é escolhida com base em uma tabela de decisão documentada. O custodiante das evidências verifica os logs relevantes e registra os identificadores antes do início da recuperação.

A equipe elabora uma matriz de contatos e autoridades de uma página. Um responsável pela resposta de segurança pode desabilitar uma chave de acesso comprometida e aplicar um controle de quarentena aprovado. O responsável pela carga de trabalho aprova a interrupção de um banco de dados de produção. O comandante do incidente pode declarar um incidente e coordenar uma resposta entre equipes. Os contatos jurídico e de privacidade são notificados de acordo com os limites internos da empresa. Cada função tem um suplente e um meio de contato testado.

Para cada serviço importante, a equipe mantém uma ficha breve de arquitetura: ID da conta, Região, responsável, dependências críticas, classificação dos dados, locais dos logs e caminho de recuperação. A ficha não contém credenciais. Ela direciona os responsáveis pela resposta ao arquivo de logs protegido e ao procedimento documentado para assumir funções. A equipe verifica se o destino dos logs está disponível para os responsáveis pela resposta e protegido contra modificações rotineiras por operadores das cargas de trabalho.

Um plano de resposta pode usar esta sequência de decisões:

```text
Validate finding and affected resource
  -> classify severity and assign incident commander
  -> preserve relevant evidence
  -> select containment action with service owner
  -> verify containment and monitor for spread
  -> remove cause and recover from known-good state
  -> document decisions, gaps, and follow-up owners
```

Esta sequência é uma orientação, não um fluxo rígido em cascata. Se a contenção falhar ou surgirem novos indicadores, retorne à análise. A AWS descreve detecção, análise, contenção, erradicação e recuperação como fases que podem ocorrer mais de uma vez e fora de uma sequência estrita. Registre o motivo pelo qual a equipe voltou a uma fase anterior.

Durante a primeira revisão, o analista descobre que o número do contato suplente está desatualizado e que a função de segurança não consegue ler o arquivo de logs em uma das Regiões. O plano não está pronto só porque o documento está completo. O responsável pelas operações atualiza o diretório de contatos; a equipe de nuvem concede o caminho de leitura aprovado; um exercício posterior comprova que ambas as mudanças funcionam. Acompanhe esses itens como descobertas de prontidão operacional, separadas das descobertas de segurança relativas a uma ameaça real.

### Compare os componentes do plano

| Componente | Responde a | Evidências a manter atualizadas |
|---|---|---|
| Pessoas | Quem lidera, aprova, investiga e se comunica? | Funções principais e suplentes identificadas, caminho de escalonamento |
| Processo | Como um evento é classificado e gerenciado? | Regras de severidade, pontos de decisão, modelo de registro |
| Tecnologia | Quais dados e ações estão disponíveis? | Caminhos dos logs, acesso às funções, ferramentas e controles testados |
| Melhoria | Como as lacunas são corrigidas? | Descobertas, responsáveis, prazos, resultados de novos testes |

## Erros comuns

- **Tratar a implantação de uma ferramenta como um plano completo.** Um detector não pode atribuir autoridade nem aprovar uma ação disruptiva. Defina as funções e decisões junto com a tecnologia.
- **Presumir que a conta de gerenciamento pode fazer tudo.** O acesso entre contas depende da configuração de funções e políticas. Teste o caminho aprovado exato para os responsáveis pela resposta.
- **Usar uma única resposta para todos os eventos.** Exposição de credenciais, malware e exposição pública de dados exigem escolhas de contenção diferentes. Use ramificações e critérios de decisão.
- **Destruir o contexto durante a contenção.** Excluir ou reconstruir um recurso cedo demais pode remover evidências. Preserve os artefatos relevantes quando a situação permitir.
- **Deixar as melhorias registradas apenas nas anotações de reuniões.** Atribua responsáveis e teste novamente as correções importantes. Caso contrário, a mesma lacuna de acesso ou contato permanece.

## Foco no exame

- Relacione a preparação de pessoas, processos e tecnologia à prontidão operacional.
- Diferencie preparação, operações de resposta a incidentes e melhoria pós-incidente.
- Escolha uma contenção que reduza o impacto e preserve opções de investigação.
- Reconheça que a resposta a incidentes na nuvem abrange contas, Regiões, equipes e fontes de evidências.

## Resumo

- Um plano de resposta conecta pessoas, processos e tecnologia antes de um evento.
- As funções designadas precisam de acesso testado, contatos atualizados e autoridade clara para tomar decisões.
- A contenção deve reduzir os danos e preservar evidências úteis sempre que possível.
- As fases de resposta podem se repetir quando novas informações alteram a investigação.
- Acompanhe as lacunas de prontidão atribuindo responsáveis, corrigindo-as e testando-as novamente.
