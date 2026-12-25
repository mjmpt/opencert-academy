---
id: itil-l-1.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.3]
lang: pt-br
title: "Ofertas de serviço e interações de serviço"
summary: "Explicar ofertas de serviço e interações que conectam provedor, consumidor e parceiros."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escalonamento de operações nos escritórios regionais
Gerentes de escritórios regionais relatam um problema recorrente durante a semana de pagamento: funcionários não conseguem entrar nas impressoras compartilhadas. Tickets circulam entre Facilities, Identidade de TI e um fornecedor externo de impressão. O fornecedor afirma que seu contrato cobre apenas reparo de hardware. Cada grupo diz ter concluído sua própria fila, mas os escritórios continuam sem imprimir os pacotes da folha no prazo. A tarefa é definir uma **oferta de serviço** clara, com limites explícitos, e corrigir as **interações de serviço** que falharam entre as equipes.
:::

## Organizar a oferta de serviço em torno dos resultados do consumidor

Uma **oferta de serviço** é a descrição formal de um ou mais serviços agrupados para atender às necessidades de um grupo específico de consumidores. Uma boa oferta evita disputas de escopo antes de um incidente ao declarar cinco itens:

1. **Grupo de consumidores-alvo:** quem pode usar a oferta, neste caso funcionários de escritórios regionais.
2. **Resultado pretendido:** o que o consumidor consegue fazer, como entrar e imprimir com confiabilidade durante a semana de pagamento.
3. **Capacidades incluídas:** bens, acesso a recursos e ações de serviço agrupadas, como diagnóstico de identidade, acesso à fila de impressão e reparo gerenciado de impressoras.
4. **Exclusões explícitas:** o que não está incluído, por exemplo, suporte a impressoras pessoais em casa.
5. **Condições de uso:** pré-requisitos e caminhos de escalonamento acordados.

Organize a oferta em torno do **resultado completo para o consumidor**, não da estrutura dos departamentos internos de TI. Sem exclusões, cada solicitação inesperada provoca acusações entre equipes. Se etapas muito relacionadas ficarem em silos sem coordenação, o próprio consumidor terá de montar o serviço.

Cada um dos cinco elementos evita uma falha específica na semana de pagamento:

- Nomear o **grupo-alvo** evita que solicitações sem direito de uso consumam capacidade de suporte no período de pico, sem excluir escritórios regionais legítimos.
- Definir o **resultado pretendido** faz Identidade, Facilities e fornecedor de impressão buscarem a impressão pontual dos pacotes, em vez de apenas fechar itens isolados da fila.
- Agrupar as **capacidades incluídas** permite que funcionários abram uma solicitação única, sem adivinhar se um defeito no leitor de crachá pertence à Identidade ou a Facilities.
- Publicar **exclusões explícitas**, como impressoras domésticas ou periféricos USB fora do padrão, dá ao Service Desk autoridade para recusar tickets fora do escopo em minutos, com educação.
- Especificar **condições de uso**, como credenciais válidas no diretório, hardware aprovado no escritório regional e prazos de escalonamento na semana de pagamento, esclarece o que o consumidor deve fornecer.

## Acompanhar interações e transferências com responsabilidade clara

O valor não nasce de uma entrada estática no catálogo. Ele se concretiza em **interações de serviço**, como solicitações, relatos de incidentes, mudanças, orientações e uso diário, que conectam consumidor, provedor e fornecedores de apoio. Os tickets circulam quando cada equipe otimiza sua própria caixa, mas ninguém é responsável pelo caminho da transferência.

No escalonamento dos escritórios, três defeitos de interação causaram **48 horas** de atraso na folha, embora cada equipe tenha atingido sua meta interna de tickets:

1. **Entrada sem estrutura:** funcionários regionais ligavam diretamente para Facilities por problemas de hardware e enviavam e-mails à Identidade de TI por erros de login. Um único incidente foi dividido em dois tickets desconectados.
2. **Perda de evidências na transferência:** ao encaminhar um ticket ao fornecedor de impressão, Facilities omitia o ID do ativo da impressora e os códigos de erro do leitor de crachá. O fornecedor rejeitava o chamado de atendimento.
3. **Ausência de um prazo de ponta a ponta:** o fornecedor contava seu SLA de reparo de hardware de **4 horas** a partir da aceitação de um chamado válido. Ninguém acompanhava o tempo total de espera desde que a impressão da folha parou.

Corrigir as interações exige uma **única pessoa responsável pelas transferências**. Neste caso, o Service Desk acompanha a relação com o consumidor desde a entrada até a verificação. Também define as evidências mínimas antes de encaminhar um ticket e mede o tempo total de restauração em relação ao prazo de pagamento.

```oca-walkthrough
{
  "id": "itil-l-1-3-interactions",
  "mode": "flow",
  "platform": "ITIL (Version 5) Service Interactions",
  "title": "Eliminar tickets devolvidos com um caminho de interação responsável",
  "caption": "O valor flui quando papéis, evidências de transferência e uma responsabilidade única pelo usuário conectam provedor, equipes internas e fornecedores contratados.",
  "trademark": "Esquema ilustrativo de gestão de serviços. ITIL é uma marca registrada da PeopleCert. A OpenCert Academy não é afiliada à PeopleCert nem endossada por ela.",
  "nodes": [
    { "id": "user", "role": "Consumidor", "label": "Equipe regional" },
    { "id": "desk", "role": "Responsável pela transferência", "label": "Service Desk" },
    { "id": "idteam", "role": "Provedor interno", "label": "Equipe de Identidade" },
    { "id": "vendor", "role": "Fornecedor", "label": "Fornecedor de impressão" }
  ],
  "edges": [
    { "from": "user", "to": "desk", "label": "entrada única" },
    { "from": "desk", "to": "idteam", "label": "verificar autenticação" },
    { "from": "idteam", "to": "vendor", "label": "encaminhar dispositivo" }
  ],
  "steps": [
    {
      "label": "1. Consumidor usa um limite claro da oferta",
      "note": "A equipe regional relata a falha de login e impressão da semana de pagamento por uma única oferta publicada, sem tentar adivinhar entre TI e Facilities.",
      "activeNodes": ["user", "desk"],
      "activeEdge": "user->desk",
      "states": { "user": "Folha bloqueada", "desk": "Responsável pelo caminho" },
      "badge": "Service Desk permanece responsável pelo caminho do consumidor"
    },
    {
      "label": "2. Evidências estruturadas seguem na transferência interna",
      "note": "Service Desk registra uma vez o ID do usuário, da impressora e o código de erro de login. Depois encaminha à Identidade com prazo de escalonamento definido.",
      "activeNodes": ["desk", "idteam"],
      "activeEdge": "desk->idteam",
      "states": { "idteam": "Verifica crachá/SSO" },
      "badge": "Evidências claras evitam repetir perguntas a quem já está frustrado"
    },
    {
      "label": "3. Fornecedor contratado realiza reparo de hardware dentro do escopo",
      "note": "Depois que a Identidade confirma credenciais válidas, o defeito do dispositivo é encaminhado pelo contrato. O Service Desk acompanha o tempo total de restauração do escritório.",
      "activeNodes": ["idteam", "vendor"],
      "activeEdge": "idteam->vendor",
      "states": { "vendor": "Repara hardware" },
      "badge": "O contrato apoia a oferta; o provedor responde pelo resultado do consumidor"
    }
  ]
}
```

## Provedor e consumidor são papéis de interação, não caixas do organograma

A mesma equipe interna pode ser **provedora** em uma interação e **consumidora** em outra:

| Contexto da interação | Papel de Workplace IT | Papel da Equipe de Identidade | Papel do fornecedor de impressão |
|---|---|---|---|
| **Entregar impressão aos escritórios regionais** | **Provedor** (responde pelo resultado completo) | Provedor interno de apoio | **Fornecedor** (faz reparo de hardware contratado) |
| **Consumir tokens de diretório SSO** | **Consumidor** | **Provedor** | Não participa |
| **Provisionar crachás de técnicos do fornecedor** | **Provedor** (concede acesso temporário) | Autoriza acesso | **Consumidor** (usa o acesso de credencial) |

Definir papéis por interação esclarece a responsabilidade. O fornecedor entrega reparos de dispositivo previstos no contrato; o provedor interno do serviço continua responsável por reunir todas as capacidades para entregar o resultado de local de trabalho à equipe.

```text
Registro publicado da oferta (Login e impressão nos escritórios regionais):
- Consumidor:          funcionários de escritórios regionais
- Resultado:           entrar e imprimir pacotes da folha sem atraso
- Incluído:            diagnóstico de identidade, acesso à fila, reparo de hardware pelo fornecedor
- Excluído:            impressoras pessoais em casa (fora do escopo)
- Responsável:         Service Desk acompanha comunicação e escalonamento de ponta a ponta
```

### Verificar a oferta corrigida na próxima semana de pagamento

Antes de declarar resolvido o escalonamento da impressão, a pessoa responsável pelo serviço de Workplace IT verifica quatro sinais no próximo ciclo mensal da folha:

1. **Uso da entrada única:** confirmar que **100 %** dos incidentes regionais de impressão e login entram pela oferta publicada, sem desvio para caixas de e-mail privadas de equipes.
2. **Nenhum ticket devolvido:** auditar transferências entre Service Desk, Identidade e fornecedor. ID de usuário, ativo da impressora e códigos de erro devem estar completos desde o primeiro envio.
3. **Tempo total de restauração:** comparar as **4 horas** do SLA de reparo de hardware do fornecedor com o tempo total desde a abertura inicial até a impressão bem-sucedida dos pacotes.
4. **Clareza de exclusões:** confirmar que solicitações fora do escopo, como impressoras domésticas, foram encerradas com referência à exclusão publicada, sem discussão improvisada.

Se o fornecedor cumprir o prazo contratado, mas a espera total ainda ultrapassar o prazo de pagamento, a pessoa responsável ajusta os prazos internos de transferência da Identidade, em vez de culpar o fornecedor.

### Diferenciar opções semelhantes sobre itil-1.3

Questões sobre ofertas e interações testam se você confunde estrutura interna com papéis voltados ao consumidor:

- Prefira ofertas completas em relação ao resultado, com exclusões explícitas, em vez de catálogos organizados apenas pelos nomes das equipes de TI.
- A responsabilidade pelo resultado de ponta a ponta é do provedor interno, mesmo quando um fornecedor externo realiza parte do trabalho técnico contratado.
- Identifique **provedor**, **consumidor** e **fornecedor** dinamicamente para a interação descrita, sem fixar o papel de um departamento pelo nome no organograma.

:::predict Pense antes de conferir: um fornecedor externo conserta a impressora dentro de seu SLA de hardware de **4 horas**, mas a equipe regional espera **2 dias** porque o ticket circula entre TI e Facilities sem ID da impressora. Quem deve corrigir a experiência completa?
**O provedor interno do serviço e a pessoa responsável pelo serviço.** O fornecedor cumpriu o reparo de hardware dentro do escopo. Reunir capacidades, transferências e resultado completo do consumidor cabe ao provedor da oferta de local de trabalho.
:::

:::warning Erros comuns em ofertas e interações de serviço
- **Publicar oferta sem exclusões explícitas:** limites vagos transformam casos extremos em disputas entre departamentos.
- **Desenhar caixas sem transferências:** equipes rápidas individualmente ainda falham quando tickets perdem contexto entre filas.
- **Confundir organograma com papel de interação:** uma equipe pode prover um serviço para cima e consumir serviços de rede ou identidade abaixo.
- **Deixar o contrato estreito do fornecedor definir o resultado ao consumidor:** cláusulas de hardware não substituem responsabilidade ponta a ponta pelo ambiente de trabalho.
:::

:::exam-lens ITIL Foundation (Version 5), pontos de verificação de itil-1.3
- Defina uma **oferta de serviço** com grupo consumidor, resultado, capacidades incluídas e **exclusões explícitas**.
- Reconheça que o valor se concretiza em **interações de serviço**. Tickets devolvidos e evidências perdidas indicam falhas que precisam de uma pessoa responsável.
- Atribua **provedor**, **consumidor** e **fornecedor** como **papéis dinâmicos por interação**, não títulos permanentes de departamentos.
:::
