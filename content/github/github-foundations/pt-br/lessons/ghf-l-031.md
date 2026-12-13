---
exam: github-foundations
lang: pt-br
id: ghf-l-031
title: Valor do código aberto e financiamento sustentável
summary: Explique os benefícios práticos da colaboração de código aberto e como o GitHub Sponsors pode apoiar pessoas e organizações
  que mantêm projetos.
---

## Cenário

Um hospital regional usa uma biblioteca de agendamento de código aberto em várias ferramentas internas. Uma pequena equipe mantém a dependência, e uma atualização de segurança está aguardando revisão. O setor de compras pergunta se o hospital pode ajudar a manter o projeto sem assumir o controle dele. A pessoa responsável pela plataforma precisa explicar o valor do desenvolvimento aberto e escolher uma forma adequada de apoio.

## O que você precisa saber

### Inspeção e reutilização compartilhadas
Projetos de código aberto disponibilizam o código-fonte sob uma licença que define como outras pessoas podem usá-lo, modificá-lo e redistribuí-lo. A disponibilidade do código-fonte permite sua inspeção e adaptação, mas não significa que todas as licenças concedam direitos idênticos ou eliminem obrigações. A organização deve identificar a licença do projeto e envolver a pessoa responsável por assuntos jurídicos ou políticas quando a redistribuição ou modificação for relevante. Na prática, as equipes podem estudar detalhes da implementação, reproduzir um defeito e propor uma correção no mesmo código usado por outras pessoas.

A reutilização pode reduzir o esforço duplicado. Um hospital não precisa criar do zero uma biblioteca de agendamento de uso geral se um projeto existente atender aos seus requisitos. A reutilização direciona o esforço para integração, testes e responsabilidade operacional. Ela também cria uma relação de dependência. A equipe precisa acompanhar versões, vulnerabilidades, expectativas de suporte e a saúde do projeto original. A disponibilidade de código aberto não é um acordo de nível de serviço. Os responsáveis pela manutenção podem ser voluntários ou uma pequena organização com capacidade limitada.

### Colaboração e revisão
Um repositório público oferece um espaço compartilhado para código, problemas e alterações propostas. As pessoas contribuidoras podem relatar problemas, esclarecer comportamentos, melhorar a documentação e enviar código. A revisão por várias pessoas pode tornar as suposições visíveis e ajudar o projeto a atender a uma gama mais ampla de usuários. A revisão, por si só, não garante a correção. O projeto ainda precisa de testes, responsabilidades claras pela manutenção, disciplina de lançamento e uma forma de lidar com problemas de segurança.

Portanto, o valor do desenvolvimento aberto vai além de não ter preço de compra. Ele pode incluir aprendizado mais rápido com trabalhos anteriores, portabilidade, revisão pela comunidade e a capacidade de participar dos rumos do projeto. Ainda há custos: alguém precisa avaliar a licença, testar atualizações, responder a incidentes e manter alterações locais. Se uma equipe mantiver uma correção privada por anos, será responsável pelo esforço de reaplicar e validar essa correção.

### GitHub Sponsors
O GitHub Sponsors permite que pessoas e organizações apoiem financeiramente os desenvolvedores e as organizações que projetam, desenvolvem e mantêm os projetos de código aberto dos quais dependem. A pessoa ou organização patrocinadora escolhe um perfil elegível para patrocínio e uma categoria oferecida por essa conta. A pessoa proprietária do perfil define as categorias e os benefícios disponíveis. O patrocínio é uma forma de direcionar apoio ao trabalho no projeto; não concede permissões no repositório, tempo de resposta garantido nem propriedade do projeto.

Uma pessoa responsável pela manutenção pode se qualificar por diferentes tipos de contribuição, não apenas por código. A documentação do GitHub inclui relatos de erros, triagem de problemas, documentação, mentoria, design e gerenciamento de projetos como exemplos de contribuição. Isso importa quando uma organização depende de trabalho que muitas vezes não aparece no artefato de lançamento. Patrocinar uma pessoa responsável pela documentação ou uma organização do projeto pode apoiar uma capacidade que melhora diretamente a usabilidade da dependência.

Antes de patrocinar, identifique a conta que receberá o apoio e o que a organização espera. Leia o perfil e as descrições das categorias. Dependendo das configurações, a pessoa ou organização patrocinadora pode receber atualizações da conta patrocinada, mas isso não equivale a um contrato de suporte. Se a dependência for essencial para os negócios, combine o apoio à comunidade com um plano interno para atualizações, resposta a incidentes e substituição. Não prometa que um patrocínio resolverá um problema específico, a menos que a pessoa responsável pela manutenção concorde separadamente em realizar esse trabalho.

## Como funciona na prática

Primeiro, o hospital registra o nome da biblioteca, a versão atual, a licença e os serviços internos que dependem dela. A equipe de segurança verifica se a atualização corrige o risco relatado e a testa em um ambiente de homologação. O setor de compras pergunta às pessoas responsáveis pela manutenção se há patrocínio disponível. O perfil do projeto contém um link para uma conta patrocinada, então o setor de compras analisa esse perfil e as categorias publicadas.

Um breve registro da decisão poderia ser assim:

```text
Dependency: clinic-scheduler
Current version: 4.2.1
Proposed version: 4.3.0
Use: appointment reminder service, staff portal
License review: approved for current internal use
Support action: propose monthly sponsorship to project organization
Operational owner: Platform Engineering
```

Esse registro não implica que o patrocínio pague por uma correção. Separadamente, a equipe abre um problema claro, com etapas para reproduzi-lo, comportamento esperado, comportamento observado e detalhes relevantes da versão. Se puder contribuir com segurança com uma correção, a equipe segue as instruções de contribuição do projeto e testa a alteração localmente. As pessoas responsáveis pela manutenção mantêm a autoridade para revisar e aceitar a contribuição.

Antes de autorizar o pagamento, o setor de compras deve verificar o beneficiário, a frequência da categoria, o valor e quaisquer benefícios declarados. Se a organização não puder patrocinar usando seu método de cobrança habitual, poderá adiar o apoio financeiro e ainda contribuir com documentação, detalhes para reprodução ou código. A decisão de patrocinar também deve ter uma pessoa responsável internamente que possa revisar as renovações e informar se a dependência continua em uso.

## Comparação

| Método de apoio | O que oferece | O que não oferece |
|---|---|---|
| GitHub Sponsors | Apoio financeiro a um desenvolvedor ou uma organização elegível | Correções garantidas, tempos de resposta ou direitos de acesso |
| Relato de problema | Detalhes para reprodução e um registro público de um problema | Compromisso de que as pessoas responsáveis pela manutenção implementarão uma correção |
| Contribuição de código | Uma alteração proposta para revisão do projeto | Aceitação automática ou lançamento no projeto original |
| Fork interno | Controle sobre uma cópia local e suas alterações | Manutenção no projeto original ou redução do trabalho de reaplicação de alterações |

## Erros comuns

- **Supor que “código aberto” significa que não há obrigações.** Verifique a licença específica e como o software é distribuído.
- **Tratar uma categoria de patrocínio como um contrato de suporte.** Leia os termos da categoria e organize o suporte operacional separadamente.
- **Financiar apenas o trabalho visível no código.** Considere contribuições de documentação, triagem e manutenção que mantêm o projeto utilizável.
- **Ignorar a responsabilidade interna.** Designe alguém para acompanhar versões, avisos de segurança e testes de atualização.
- **Manter uma correção privada por muito tempo sem um plano.** Envie uma contribuição quando apropriado ou reserve recursos para manter a divergência.

## Foco no exame

- Explique por que a disponibilidade do código-fonte pode permitir inspeção, reutilização e contribuição, embora ainda seja necessário revisar a licença.
- Diferencie o apoio da comunidade de um compromisso contratual de serviço.
- Identifique o GitHub Sponsors como uma forma de apoiar financeiramente pessoas contribuidoras e organizações elegíveis do projeto.
- Reconheça que o uso de código aberto ainda exige responsabilidade operacional e manutenção das dependências.

### Avaliar o valor ao longo do tempo
Uma avaliação útil considera todo o ciclo de vida, não apenas a instalação inicial. Pergunte como o projeto publica lançamentos, comunica alterações incompatíveis, lida com vulnerabilidades relatadas e documenta as versões com suporte. Compare essas práticas com a função da dependência no seu serviço. Uma ferramenta usada em um protótipo não crítico pode precisar de uma revisão menos rigorosa do que uma biblioteca que processa registros de pacientes ou controla um fluxo de trabalho em produção. O objetivo é ter uma responsabilidade proporcional, sem tratar todas as dependências como se tivessem o mesmo risco.

A participação em projetos de código aberto também pode melhorar o entendimento da organização. Um relato de problema bem escrito obriga uma equipe a isolar as condições que provocam uma falha. Uma contribuição à documentação pode revelar uma suposição de configuração compartilhada por vários grupos internos. Quando aceitas no projeto original, essas melhorias beneficiam outras pessoas, enquanto quem contribuiu aprende com a revisão e as convenções do projeto. Mantenha os testes internos, pois a aceitação no projeto original não valida a implantação, a configuração nem o tratamento de dados da organização.

## Resumo

- O desenvolvimento aberto pode facilitar a inspeção, reutilização, discussão e melhoria do código.
- Os termos da licença continuam relevantes para o uso, a modificação e a redistribuição.
- O GitHub Sponsors direciona apoio financeiro a desenvolvedores e organizações elegíveis.
- O patrocínio, por si só, não concede controle, garante uma correção nem substitui o planejamento interno de suporte.
- As equipes devem acompanhar as dependências das quais dependem e contribuir de maneiras compatíveis com as orientações do projeto.
