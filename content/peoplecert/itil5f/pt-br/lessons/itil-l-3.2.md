---
id: itil-l-3.2
exam: itil5f
lang: pt-br
title: "Atividades de descoberta e desenho"
summary: "Explique descobrir demanda e desenhar produtos e serviços que se encaixam nos resultados."
---

## Cenário

Um conselho municipal quer um único portal de permissões depois que os residentes usam seis sites, caixas de e-mail e uma fila telefônica para licenças de rotina. Desenvolvedores cotam um preço de construção em poucos dias, enquanto equipes de negócio avisam que as regras legais diferem por tipo de permissão e a equipe de linha de frente espera picos de demanda após eleições. O patrocinador pergunta o que descoberta e desenho precisam resolver antes da aquisição, para que o conselho não compre um sistema elegante de formulários que quebre no primeiro prazo legal que encontrar.

## O que você precisa saber

### Descoberta prova o problema e a demanda

A descoberta identifica o problema do consumidor, os grupos afetados, o custo e a dor atuais e o resultado que vale financiar. A evidência inclui volumes, demanda por falha, restrições legais, gambiarras da equipe e pesquisa com usuários. A descoberta também testa se a demanda é real, recorrente e dimensionada corretamente. Pular a descoberta produz construções confiantes para problemas inventados, por isso cenários de exame colocam demanda pouco clara no início do ciclo de vida.

Em um cenário, procure evidência coletada antes da conversa sobre solução. Volumes, causas de erro e deveres legais pertencem à descoberta. Telas e fornecedores pertencem ao momento posterior.

### Desenho ajusta resultado, contexto e restrições

O desenho transforma o problema descoberto em uma forma de oferta: resultados, escopo, interações, papéis, necessidades de informação, entradas de parceiros e medidas. Um bom desenho respeita lei, acessibilidade, realidade de pessoal e limites de fornecedores ao mesmo tempo. Ele também decide o que não será oferecido, o que protege o escopo durante a construção. Desenho não é decoração ou apenas refinamento de interface; é o registro de decisões que construtores e operadores herdam.

Teste afirmações de desenho perguntando quais restrições foram respeitadas e quais exclusões foram escritas. Um desenho sem exclusões e sem modelo operacional crescerá durante a construção.

### Qualidade da evidência condiciona a passagem de descobrir para desenhar

A descoberta produz achados de qualidade desigual. Entrevistas, dados de chamados e gambiarras observadas têm pesos diferentes, e um desenho construído sobre evidência fraca herda essa fraqueza. Um estágio disciplinado de descoberta gradua sua evidência, declara níveis de confiança e registra o que permanece desconhecido. O desenho então se compromete fortemente onde a evidência é forte e mantém opções abertas onde ela é fraca. Essa graduação evita a falha comum em que uma anedota vívida lança uma construção cara.

Verifique se os resultados da descoberta declaram força da evidência e desconhecimentos. O desenho deve herdar níveis de confiança, e não apenas conclusões.

### A descoberta continua após o desenho

Entender a demanda não é uma fase que termina quando o desenho começa. Reações a protótipos, restrições de construção e a operação inicial revelam detalhes de demanda que a descoberta perdeu. Tratar a descoberta como uma rede contínua de sensores, alimentada por temas de suporte e medidas de resultado, mantém o desenho honesto à medida que a realidade chega. Equipes que encerram a descoberta cedo defendem suas primeiras premissas. Equipes que continuam ouvindo revisam barato, enquanto a revisão ainda é possível.

Mantenha canais de descoberta abertos após a aprovação do desenho. Evidência tardia de demanda é normal, e o ciclo de vida tem ciclos construídos para ela.

### Envolvimento das partes interessadas melhora ambos os estágios

Consumidores, equipe de linha de frente, responsáveis por risco e fornecedores revelam fatos que documentos escondem. Workshops, acompanhamento do trabalho, protótipos e dados de piloto revelam casos extremos enquanto a mudança é barata. O envolvimento precisa ser estruturado, com decisões registradas e divergência preservada, ou a voz mais alta se torna o desenho. Descoberta e desenho, portanto, precisam de facilitação e disciplina de evidência, e não apenas de entusiasmo e notas adesivas.

Escolha opções que envolvem papéis afetados cedo e registram sua evidência. Consulta tardia após a aquisição geralmente funciona como anúncio, e não como desenho.

A verificação precisa de uma observação nova, e não de uma lembrança da mudança recém-feita. Reabra o registro do chamado para a sprint de descoberta e desenho das permissões e compare o valor anterior, a ação tomada e o valor posterior nos mesmos campos. Verifique também a persistência, além do resultado imediato: uma configuração salva no lugar errado, uma função concedida ao grupo errado ou um documento vinculado a partir do registro de serviço errado passarão em uma olhada rápida e falharão na próxima auditoria ou no próximo incidente. Olhe também para os vizinhos. Se um registro de fornecedor mudou, confirme que o registro do consumidor do serviço ainda aponta para o contrato vigente. Se um mapa de fluxo de valor mudou, confirme que o responsável e as contagens atuais de etapas ainda correspondem ao quadro da equipe. Se um guia de prática foi atualizado, confirme que o procedimento local aponta para a nova versão e não para uma cópia baixada da qual ninguém é mais responsável. Registre a fonte exata que você consultou, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você faça login novamente. Esse hábito transforma uma resposta plausível em evidência, e é a evidência que as opções do exame recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo, ao escopo e à restrição declarados.

## Como funciona na prática

Execute a descoberta e o desenho para o portal de permissões como uma sprint de evidência antes da aquisição.

1. Colete doze meses de volumes, erros, demanda telefônica e desempenho frente a prazos legais por tipo de permissão.
2. Acompanhe a equipe de linha de frente durante semanas de pico e registre gambiarras informais com suas causas.
3. Entreviste residentes, empresas, equipe jurídica e especialistas em acessibilidade sobre requisitos de resultado.
4. Rascunhe o escopo da oferta com inclusões, exclusões e verificações legais para cada família de permissões.
5. Prototipe as duas jornadas mais difíceis e teste-as com usuários e equipe reais antes da aquisição.
6. Publique o registro de decisão do desenho com medidas, responsáveis e riscos não resolvidos para o patrocinador.

```text
discovery evidence: volumes, failures, legal duties, workarounds
design scope: outcomes, inclusions, exclusions
constraints: statute, accessibility, staffing, suppliers
prototype: two hardest permit journeys
decision record: measures, owners, risks
```

A sprint reverte o hábito de cotar primeiro. A aquisição agora precifica uma oferta definida em vez de um palpite. Gambiarras da linha de frente se tornam entradas de desenho, o que protege a construção de redescobri-las durante a transição. O patrocinador pode financiar os achados da descoberta com confiança porque cada afirmação rastreia até demanda observada ou dever legal.

| Atividade | Resultado principal | Falha tardia prevenida |
|---|---|---|
| Descobrir | Problema, demanda, restrições | Construir para necessidade inventada |
| Desenhar | Forma e limites da oferta | Crescimento de escopo durante a construção |
| Prototipar | Jornadas difíceis testadas | Surpresas de prazo legal |

## Armadilhas comuns

- **Cotar uma construção antes da descoberta.** Um preço preciso para o problema errado ainda é desperdício.
- **Desenhar apenas telas.** Papéis, lei, dados e parceiros decidem o sucesso tanto quanto as interfaces.
- **Consultar após a aquisição.** Envolvimento tardio anuncia decisões em vez de melhorá-las.
- **Ignorar gambiarras.** Atalhos da equipe frequentemente codificam restrições reais que o desenho deve respeitar.
- **Pular exclusões.** Escopo sem limites garante esforço de construção e cronogramas disputados.

## Foco do exame

- Coloque evidência de demanda antes da seleção de solução em questões de descoberta.
- Julgue o desenho por resultados, restrições, limites e modelo operacional em conjunto.
- Envolva papéis afetados cedo e preserve a divergência no registro.
- Use protótipos para jornadas difíceis antes de comprometer fundos de aquisição.

## Resumo

- A sprint de descoberta e desenho das permissões: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Descoberta prova o problema e a demanda**: A descoberta identifica o problema do consumidor, os grupos afetados, o custo e a dor atuais e o resultado que vale financiar.
- **Desenho ajusta resultado, contexto e restrições**: O desenho transforma o problema descoberto em uma forma de oferta: resultados, escopo, interações, papéis, necessidades de informação, entradas de parceiros e medidas.
- **Qualidade da evidência condiciona a passagem de descobrir para desenhar**: A descoberta produz achados de qualidade desigual.
- **A descoberta continua após o desenho**: Entender a demanda não é uma fase que termina quando o desenho começa.
- **Envolvimento das partes interessadas melhora ambos os estágios**: Consumidores, equipe de linha de frente, responsáveis por risco e fornecedores revelam fatos que documentos escondem.
- Feche o chamado somente quando uma nova verificação corresponde ao objetivo e a evidência está escrita no registro.
