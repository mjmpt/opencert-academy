---
id: clf-l-1.1
exam: clf-c02
lang: pt-br
title: "Por que as empresas migram para a AWS: as seis vantagens da computação em nuvem"
summary: "Custo variável, economia de escala, fim do chute sobre capacidade, rapidez, sem manutenção de datacenter e alcance global, além de alta disponibilidade, elasticidade e agilidade, cada uma ligada a uma decisão real."
---

## Cenário

Um varejista regional roda a loja virtual em seis servidores em um rack alugado. Todo novembro a loja fica lenta durante a promoção de fim de ano, e duas vezes no ano passado a página de checkout ficou fora do ar por uma hora. Todo fevereiro os mesmos servidores ficam com 10 por cento de carga. O aluguel do rack e a renovação do hardware vencem no ano que vem, e o orçamento para servidores novos já está na mesa da diretora financeira. Ela abre um chamado para o responsável de TI: "Antes de assinar este orçamento, me diga em palavras simples o que muda se a loja for para a AWS, e quais dessas mudanças podemos medir."

O responsável de TI precisa responder com os benefícios que a própria AWS descreve, ligar cada um a uma linha do orçamento ou a um incidente passado, e evitar prometer coisas que a nuvem não faz sozinha.

## O que você precisa saber

### As seis vantagens em uma tabela

A AWS descreve seis vantagens da computação em nuvem em seu whitepaper de visão geral. A prova espera que você associe cada uma a uma situação de negócio, então estude-as como decisões, não como slogans.

| Vantagem | O que significa na prática | Exemplo do varejista |
|---|---|---|
| **Trocar despesa fixa por despesa variável** | Não há compra de servidores antecipada. Você paga pelo que usa, quando usa | Não há orçamento de servidor para assinar; a conta acompanha o tráfego |
| **Aproveitar a economia de escala** | A AWS compra e opera em uma escala que nenhuma empresa sozinha alcança, então o preço por unidade é menor | Computação por hora custa menos do que o varejista conseguiria construir |
| **Parar de adivinhar a capacidade** | Adicione ou remova capacidade em minutos, em vez de comprar para o pico | Não é preciso dimensionar seis servidores para um mês por ano |
| **Ganhar velocidade e agilidade** | Recursos novos estão a poucos cliques ou um comando de distância | Uma cópia de teste da loja para a nova busca, no mesmo dia |
| **Parar de gastar com a operação e a manutenção de datacenters** | O tempo da equipe sai de racks e cabos e vai para o trabalho que o cliente percebe | As duas pessoas que trocam discos passam a trabalhar na loja |
| **Chegar ao mundo todo em minutos** | Implante em Regiões da AWS espalhadas pelo mundo com alguns cliques | Uma vitrine para clientes em outro país, sem contrato de datacenter lá |

### Trocar despesa fixa por despesa variável

No ambiente local, o varejista paga pelos seis servidores, vendendo um item ou dez mil. Isso é uma **despesa fixa** e, muitas vezes, uma **despesa de capital (CapEx)**: dinheiro gasto antecipadamente em ativos que perdem valor. Na AWS, a loja paga por segundo ou por hora pelas instâncias em execução, por GB pelo armazenamento e por GB de dados enviados para fora. Isso é uma **despesa variável**, normalmente tratada como **despesa operacional (OpEx)**. Quando o tráfego cai em fevereiro, a conta cai junto. Quando um experimento falha, a equipe apaga os recursos e para de pagar por eles.

### Aproveitar a economia de escala

A AWS opera milhões de servidores para centenas de milhares de clientes. Comprar hardware, energia e capacidade de rede nessa escala reduz o custo unitário, e a AWS repassou reduções de preço ao longo do tempo. O varejista não consegue negociar esse tipo de preço para seis servidores. Note o que essa vantagem não é: não se trata de o varejista usar menos recursos. Isso é o dimensionamento correto, uma ideia separada, tratada na aula de economia de nuvem.

### Parar de adivinhar a capacidade

Quando você compra hardware, você chuta. Se chutar alto demais, paga por servidores ociosos em fevereiro. Se chutar baixo demais, o checkout expira em novembro. Na nuvem você pode começar pequeno e adicionar capacidade quando precisar, muitas vezes automaticamente. É esta a vantagem que responde às duas quedas do período de fim de ano.

### Ganhar velocidade e agilidade

Um servidor novo no ambiente local precisa de um pedido de compra, entrega, instalação no rack, cabeamento e instalação do sistema operacional. Isso pode levar semanas. Na AWS, o mesmo servidor fica pronto em minutos. Como recursos são baratos para criar e baratos para apagar, as equipes testam mais ideias. Um experimento que falha custa algumas horas de computação, não um servidor parado em um canto por quatro anos.

### Parar de gastar com a operação e a manutenção de datacenters

Manter um datacenter significa energia, refrigeração, segurança física, peças de reposição e pessoas de plantão para trocar um disco que falhou. A AWS assume esse trabalho. A equipe do varejista pode dedicar seu tempo ao produto, à velocidade da loja e aos clientes. A AWS chama isso de focar no trabalho que diferencia o seu negócio.

### Chegar ao mundo todo em minutos

A AWS tem Regiões em vários continentes. Cada Região contém várias **Zonas de Disponibilidade**, que são locais isolados com energia e rede próprias. Uma empresa pode implantar a mesma aplicação em outra Região para atender usuários de lá com menor latência, sem assinar um contrato de locação no exterior.

### Alta disponibilidade, elasticidade e agilidade

A tarefa do exame nomeia três benefícios relacionados. Eles soam parecidos, então compare-os com cuidado.

| Benefício | Pergunta que responde | Como a AWS entrega |
|---|---|---|
| **Alta disponibilidade** | A carga continua rodando quando um componente falha? | Cópias em mais de uma Zona de Disponibilidade e balanceadores de carga que enviam tráfego só para servidores saudáveis |
| **Elasticidade** | A capacidade acompanha a demanda automaticamente, para cima e para baixo? | O Amazon EC2 Auto Scaling adiciona instâncias no pico e as remove depois |
| **Agilidade** | Quão rápido podemos ir da ideia a um teste em execução? | Recursos sob demanda, serviços gerenciados, infraestrutura como código |

**Escalabilidade** é próxima de elasticidade. Um sistema escalável pode crescer para atender mais carga. Um sistema elástico cresce e diminui sozinho conforme a carga muda. Todo sistema elástico é escalável, mas um sistema que você aumenta à mão uma vez por ano é escalável e não elástico.

## Como funciona na prática

O responsável de TI escreve uma comparação de uma página para a diretora financeira. Os números são unidades de planejamento, não preços, então a comparação continua válida quando os preços mudarem.

```text
Hoje (ambiente local)
  Servidores comprados para o pico:      6
  Uso médio fora de novembro:            10 por cento
  Renovação de hardware a cada 4 anos:   1 orçamento, pago à vista
  Tempo da equipe com hardware:          cerca de 1 dia por semana

Proposta (AWS, uma Região, duas Zonas de Disponibilidade)
  Servidores web de base:                2 (um por Zona de Disponibilidade)
  Pico de novembro:                      até 8, adicionados pelo Auto Scaling
  Banco de dados:                        gerenciado, com um standby na segunda zona
  Custo de hardware à vista:             nenhum
  Tempo da equipe com hardware:          nenhum

O que a área financeira verá
  A conta mensal sobe em novembro e cai a partir de janeiro
  Nenhum orçamento de renovação no ano 4
```

### Ligando cada linha a uma vantagem

- Nenhum orçamento antecipado e uma conta que acompanha o tráfego: **trocar despesa fixa por despesa variável**.
- Dois servidores na maior parte do ano e oito em novembro: **parar de adivinhar a capacidade**, entregue pela **elasticidade**.
- Um servidor em cada uma de duas Zonas de Disponibilidade e um standby do banco de dados: **alta disponibilidade**. Se uma zona tiver um problema, a outra mantém a loja no ar.
- Uma cópia de teste da loja criada a partir de um modelo em minutos: **velocidade e agilidade**.
- Sem troca de discos e sem visitas ao rack: **parar de gastar com a operação de datacenters**.

### Verificando a presença global

O responsável de TI mostra à diretora como as Regiões e as zonas aparecem em uma conta. No Console de Gerenciamento da AWS, o seletor de Região na barra superior lista as Regiões. Pelo terminal:

```text
aws ec2 describe-availability-zones --region eu-west-1 --query "AvailabilityZones[].ZoneName"
```

O comando lista os nomes das zonas de uma Região. Cada uma delas é um domínio de falha separado que a loja pode usar.

### O que medir depois da migração

A diretora financeira pediu resultados mensuráveis. O responsável de TI se compromete com quatro números para o primeiro ano: custo mensal por pedido, minutos de indisponibilidade do checkout, tempo para criar um ambiente de teste e horas da equipe gastas com hardware. Cada número se liga a uma vantagem, então a revisão em doze meses será uma comparação, não uma opinião.

## Armadilhas comuns

- **Confundir economia de escala com economizar usando menos.** Economia de escala são os preços unitários menores da AWS. Desligar servidores ociosos é dimensionamento correto, e isso é trabalho seu.
- **Misturar elasticidade com alta disponibilidade.** Elasticidade acompanha a demanda. Alta disponibilidade sobrevive a falhas. Um projeto pode ter uma sem a outra.
- **Presumir que a nuvem é sempre mais barata.** Um servidor deixado rodando em tamanho completo o ano todo pode custar mais do que o planejado. A vantagem é poder ajustar o custo ao uso, não que o custo caia sozinho.
- **Achar que um servidor único na nuvem é altamente disponível.** A alta disponibilidade vem do seu projeto, como cópias em duas Zonas de Disponibilidade, não da palavra nuvem.
- **Tratar "chegar ao mundo todo" como mover dados para o exterior por padrão.** Os dados ficam na Região que você escolhe. Estar em várias Regiões é uma opção, não uma cópia automática.

## Foco do exame

- Associe uma afirmação de negócio a uma das seis vantagens, por exemplo "sem investimento antecipado" a despesa variável.
- Diferencie elasticidade, escalabilidade, alta disponibilidade e agilidade em um cenário curto.
- Reconheça que a economia de escala reduz os preços da AWS, enquanto o dimensionamento correto reduz o seu próprio desperdício.
- Explique em palavras simples a mudança de CapEx para OpEx.
- Saiba que as Zonas de Disponibilidade são a base da alta disponibilidade dentro de uma Região.

## Resumo

- A AWS nomeia seis vantagens: despesa variável, economia de escala, fim do chute sobre capacidade, velocidade e agilidade, sem manutenção de datacenter e alcance global.
- Despesa variável significa pagar pelo que roda, normalmente como despesa operacional.
- A elasticidade muda a capacidade conforme a demanda, automaticamente. A alta disponibilidade mantém uma carga rodando apesar das falhas.
- Agilidade é o tempo curto entre a ideia e um experimento em execução, com baixo custo para falhar.
- Regiões e Zonas de Disponibilidade tornam possível o alcance global e a alta disponibilidade, mas o seu projeto precisa usá-las.
