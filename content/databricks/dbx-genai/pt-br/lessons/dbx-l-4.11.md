---
id: dbx-l-4.11
exam: dbx-genai
lang: pt-br
title: "Configurar um armazenamento persistente para memória intermediária e informação estruturada"
summary: "['Sessões guardam o estado de trabalho de uma interação entre reinicializações.', 'Memória durável persiste conhecimento entre conversas sob regras de consentimento e retenção.', 'Armazenamentos estruturados, e não prosa de prompt, são o sistema de registro.', 'Chaves e escritas idempotentes tornam retomada e nova tentativa seguras.', 'Caminhos de exclusão fazem parte da configuração de estado, e não polimento posterior.']"
---
## Cenário

Um assistente em várias etapas perde contexto entre etapas. Resultados de ferramentas, preferências de usuário aprendidas em uma sessão e estado intermediário de raciocínio vivem apenas em texto de prompt, então uma reinicialização ou uma conversa mais longa corrompe o fluxo. O engenheiro deve configurar um armazenamento persistente de dados para memória intermediária e informação estruturada, com sessões delimitadas a uma interação e memória durável governada separadamente.

## O que você precisa saber

### Sessões e memória são escopos diferentes de estado

Estado de sessão guarda o contexto de trabalho de uma interação, como mensagens, chamadas de ferramentas e resultados intermediários que devem sobreviver a reinicializações dentro dessa conversa. Memória durável guarda conhecimento que deve persistir entre conversas, como preferências de usuário ou fatos aprendidos, sob governança que o dono controla. Confundir os escopos ou perde estado de trabalho na reinicialização ou vaza conteúdo de uma conversa para cada conversa futura. A orientação de agentes do Databricks separa lojas de sessões e memória com backends gerenciados, e a distinção de escopo é o núcleo do desenho. Enunciados de exame que descrevem estado intermediário perdido apontam para persistência de sessão, enquanto enunciados que descrevem carregamento indesejado de preferências apontam para controle de escopo de memória.

### Estado estruturado pertence a tabelas e lojas, e não a prosa de prompt

Resultados intermediários que etapas posteriores consomem devem ser guardados como registros estruturados com chaves, campos e retenção, em tabelas governadas ou nas lojas gerenciadas de sessão e memória que a plataforma fornece. Texto de prompt é uma renderização de estado selecionado para o modelo, nunca o sistema de registro. Armazenamento estruturado permite retomada após falha, auditoria de resultados de ferramentas e repetição seletiva dos campos de que uma etapa precisa. Enunciados que descrevem valores importantes sobrevivendo apenas dentro de um prompt longo descrevem desenho frágil de estado. A correção é uma loja nomeada com desenho de chaves, escrita por etapas e lida por etapas sob contratos explícitos.

### Retenção e privacidade seguem a classificação de estado

Transcrições de sessão e memórias duráveis podem conter informação pessoal ou sensível, então períodos de retenção, permissões de leitura e caminhos de exclusão devem ser declarados quando a loja é configurada. Uma loja sem caminho de exclusão transforma retirada de consentimento e pedidos de correção em arqueologia. Colocação de governança no Unity Catalog ou nas lojas gerenciadas de agentes determina quem pode consultar o estado e por quanto tempo ele vive. Cenários de exame que mencionam registros intermediários indefinidos ou memórias seguindo usuários entre contextos sem consentimento testam disciplina de retenção. Nomeie o dono, a regra de retenção e o caminho de exclusão ao lado do desenho da loja, ou o desenho está incompleto.

### Desenho de estado conecta etapas por chaves, e não pela memória do leitor

Cada etapa escreve resultados sob uma chave de sessão ou conversa, e etapas posteriores leem por essa chave, para qualquer trabalhador poder retomar o fluxo. Idempotência importa quando uma etapa tenta de novo: escritas devem sobrescrever ou fazer upsert por chave, em vez de anexar duplicadas que a próxima etapa lê duas vezes. Disciplina de esquema para informação estruturada segue o padrão de tabela de fragmentos do domínio dois, com identificadores primeiro e campos de payload depois. Opções de exame que dependem de um único processo longevo lembrando tudo falham no teste de reinicialização. Declare chave, etapa escritora, etapas leitoras e comportamento de nova tentativa, e o desenho do armazenamento está completo.

## Como funciona na prática

O exemplo modela registros de sessão e memória como dicionários com chave. Um desenho de produção vincula esses registros às lojas gerenciadas e tabelas governadas que o espaço de trabalho fornece.

```python
session = {
    'session_id': 's-1042',
    'stage_results': {'warranty': {'in_warranty': True}},
}

memory = {
    'user_id': 'u-77',
    'preferences': {'region': 'eu', 'language': 'en'},
}

def resume_stage(session_record, stage_name):
    return session_record['stage_results'].get(stage_name)
```

Os dois registros vivem em escopos diferentes por um motivo. O registro de sessão carrega resultados intermediários de etapas sob uma chave de sessão, para um trabalhador reiniciado poder retomar na verificação de compatibilidade, em vez de refazer a consulta de garantia. O registro de memória carrega preferências duráveis sob uma chave de usuário, governadas por regras de retenção e consentimento, e nunca mesclado silenciosamente a sessões sem relação. Leitores buscam por chave, em vez de reler histórico de prompt. Revisores devem pedir desenho de chaves, comportamento de nova tentativa, regra de retenção e caminho de exclusão para cada loja da proposta. Perder qualquer resposta localiza a falha de estado que o enunciado de exame plantou, seja sintoma contexto perdido, novas tentativas duplicadas ou carregamento de privacidade. Um artefato de implantação é reproduzível apenas quanto a sua dependência menos visível. Liste modelo, modelo de embedding, índice ou tabela, prompt e cada versão de pacote antes de chamar uma montagem de terminada. Quando um endpoint de serviço se comporta mal, essa lista diz qual camada testar primeiro e para o erro comum de reconstruir a cadeia enquanto a falha real está em um índice desatualizado. Guarde a lista com a versão do modelo, e não em uma mensagem de chat. Revisões de implantação devem ensaiar as operações tediosas antes do lançamento empolgante. Teste rollback da versão do modelo, do alias de prompt e do vínculo de índice separadamente e depois teste reverter o conjunto coerente junto. Confirme que registros da versão anterior permanecem consultáveis após rollback, porque análise de incidentes precisa dos dois lados do limite. Verifique que permissões ainda negam usuários restritos no caminho revertido, pois concessões emergenciais de acesso feitas durante o lançamento têm hábito de virar permanentes. Uma equipe que ensaiou esses movimentos restaura o serviço em minutos. Uma equipe que os ensaia pela primeira vez durante um incidente visível a executivos os aprenderá a preço cheio. Dimensionamento e retenção de loja de sessões merecem atenção operacional junto com desenho lógico. Sessões longevas acumulam resultados de ferramentas e transcrições, então o desenho declara vida máxima de sessão, comportamento de arquivamento para interações concluídas e alertas de capacidade para a loja. Lojas de memória crescem usuário por usuário, tornando teste de caminho de exclusão e exportação por usuário um dever recorrente, e não tarefa de lançamento. Essas cláusulas operacionais raramente aparecem em demonstrações, razão pela qual cenários de exame codificam falhas de estado como crescimento sem limite ou históricos impossíveis de apagar. Configure retenção e exclusão na criação, monitore crescimento da loja por escopo e ensaie uma exclusão de usuário antes de reguladores pedirem prova.

### Comparação

| Escopo de estado | Chave | Escritas e leituras |
| --- | --- | --- |
| Estado de sessão | Identificador de sessão ou conversa | Etapas escrevem resultados, etapas posteriores retomam por chave |
| Memória durável | Identificador de usuário ou agente sob regras de consentimento | Preferências persistem entre conversas deliberadamente |
| Tabelas estruturadas | Chaves de domínio, como identificadores de ticket ou documento | Registros intermediários governados para auditoria e repetição |
| Renderização de prompt | Campos selecionados do estado guardado | Modelo vê uma visão, nunca o sistema de registro |

Sessões delimitam uma interação. Memória persiste deliberadamente sob governança. Prompts renderizam apenas estado selecionado.

## Armadilhas comuns

- Manter estado intermediário apenas em texto de prompt que reinicializações e novas tentativas corrompem.
- Mesclar estado de trabalho de sessão com memória durável de usuário em uma única loja indiferenciada.
- Anexar resultados de etapas sob nova tentativa para etapas posteriores lerem duplicadas.
- Configurar retenção para sempre sem caminho de exclusão para estado pessoal.
- Deixar preferências vazarem entre usuários ou contextos por chaves compartilhadas de estado.

## Foco do exame

- Separe estado de trabalho delimitado por sessão de memória durável governada.
- Guarde resultados intermediários como registros estruturados com chave, renderizados seletivamente em prompts.
- Declare retenção, permissões e caminhos de exclusão para cada loja de estado.
- Desenhe chaves e comportamento de nova tentativa para qualquer trabalhador poder retomar uma etapa.

## Resumo

- Sessões guardam o estado de trabalho de uma interação entre reinicializações.
- Memória durável persiste conhecimento entre conversas sob regras de consentimento e retenção.
- Armazenamentos estruturados, e não prosa de prompt, são o sistema de registro.
- Chaves e escritas idempotentes tornam retomada e nova tentativa seguras.
- Caminhos de exclusão fazem parte da configuração de estado, e não polimento posterior.
