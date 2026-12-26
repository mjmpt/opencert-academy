---
id: cysa-l-2.1b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.1
lang: pt-br
title: 'Planejamento de varreduras: escopo, agendamento, sensibilidade e integração com desenvolvimento seguro'
summary: Como planejar varreduras considerando janelas de negócio, posicionamento do scanner, escopo e pipeline de desenvolvimento de software.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)
  checked: 2026-11-23
  expect:
  - technical guide to information security testing
- url: https://www.cisecurity.org/cis-benchmarks
  title: CIS Benchmarks (CIS)
  checked: 2026-11-23
  expect:
  - benchmarks
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10 (OWASP)
  checked: 2026-11-23
  expect:
  - web application security risks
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
Uma empresa de comércio eletrônico executou uma varredura completa em uma tarde de sexta-feira, durante o horário de maior movimento. O scanner abriu milhares de conexões ao serviço de checkout, triplicou o tempo de resposta e encheu a linha de suporte com reclamações de clientes. Separadamente, a equipe de desenvolvimento publica software duas vezes por dia, mas a varredura mensal deixa uma biblioteca vulnerável em produção por semanas. Você precisa de um plano que examine com frequência suficiente para ser útil e com cuidado suficiente para não causar impacto.
:::

## O que você precisa saber

### Escopo

O escopo define quais ativos, redes, contas e aplicações entram na varredura e quais ficam de fora. Um escopo por escrito protege o negócio, evitando exames inesperados em sistemas de parceiros, e o analista, ao definir claramente a autorização. Deve listar:

- Intervalos de IP, domínios e contas de nuvem incluídos.
- Exclusões, como sistemas hospedados por terceiros que a organização não possui, com a justificativa.
- Sistemas que exigem cuidado especial, como OT, dispositivos médicos e equipamentos legados.
- Quem aprova mudanças no escopo.

Examinar sem permissão sistemas que a organização não possui pode violar leis e contratos. Em nuvem e SaaS, siga a política do provedor para testes de penetração e varreduras.

### Agendamento e frequência

A frequência deve acompanhar o risco, a velocidade de mudança e a exposição. Sistemas expostos à internet e ativos que mudam diariamente precisam de verificações mais frequentes que sistemas internos estáveis. Normas de conformidade podem definir um mínimo, mas esse mínimo não deve ser a meta. Combine varreduras agendadas com varreduras acionadas por eventos: após criar um servidor, aplicar um patch, para verificá-lo, ou após o anúncio de uma vulnerabilidade importante.

Janelas de manutenção reduzem a carga em produção. Escolha horários de menor impacto para o negócio, avise os responsáveis pelo serviço e combine quem interromperá a varredura se houver problemas.

### Posicionamento do scanner e desenho de rede

- **Scanners internos** dentro das zonas veem o que um usuário interno vê e podem se autenticar nos hosts. Posicione-os de modo que as regras do firewall não ocultem os alvos. Firewalls entre scanner e alvos podem causar falsos negativos.
- **Scanners externos**, muitas vezes hospedados na nuvem por um provedor, representam a visão da internet.
- **Mecanismos de varredura remotos** ou agentes cobrem filiais e redes de nuvem sem exigir regras amplas de firewall.
- **Largura de banda e desempenho.** Limite hosts e verificações simultâneos e use verificações seguras para não derrubar serviços. Considere limites de taxa para aplicações frágeis.

### Sensibilidade e templates

Scanners oferecem templates: somente descoberta, rede básica, auditoria completa, aplicação web e conformidade. Uma varredura com todos os plugins e contas padrão pode causar interrupções. Configurações de “nível de sensibilidade” determinam a agressividade dos testes e se o scanner tentará causar negação de serviço. Mantenha políticas separadas para grupos de ativos em vez de um único perfil global.

### Integração com desenvolvimento de software

A varredura custa menos antes do lançamento. Etapas comuns em um pipeline de desenvolvimento seguro:

| Etapa | Método | Detecta |
| --- | --- | --- |
| Commit de código | Teste estático de segurança de aplicações (SAST), busca de segredos | Padrões inseguros no código, chaves incluídas no repositório |
| Build | Análise de composição de software (SCA) | Bibliotecas open source vulneráveis e problemas de licença |
| Empacotamento | Varredura de imagens de contêineres e infraestrutura como código | Imagens-base vulneráveis e templates arriscados |
| Teste | Teste dinâmico de segurança de aplicações (DAST) | Falhas em tempo de execução, como injeção e configurações incorretas |
| Implantação | Verificações de políticas e linhas de base de configuração | Desvios dos padrões |
| Execução | Varredura de vulnerabilidades em tempo de execução e gerenciamento da postura de nuvem | Novas CVEs em software implantado |

Uma lista de materiais de software (SBOM) lista os componentes de uma build. Quando surge uma nova CVE, permite responder em minutos: “Onde usamos essa biblioteca?”. O OWASP Top 10 oferece uma linguagem comum para problemas de aplicação procurados pelos scanners, como injeção, controle de acesso quebrado e componentes vulneráveis.

### Varredura de conformidade

Uma varredura contra uma linha de base, como CIS Benchmark ou padrão interno, verifica configurações, não apenas patches. Adapte a linha de base ao ambiente e registre desvios aprovados.

## Como funciona na prática

Resolva os dois problemas da empresa de comércio eletrônico.

**1. Defina escopo e agenda.**

```text
Padrão de varredura v2
Expostos à Internet (shop.example.com, api.example.com): varredura externa semanal (ter. 03:00 UTC), além de após cada versão
Servidores internos: semanal com credenciais, sáb. 01:00-05:00 no horário local
Notebooks: agente, contínuo, relatório diário
Serviço de checkout: varrer apenas com o scanner a 5 solicitações/segundo, verificações seguras, nunca sex. 12:00-20:00 no horário local
Contas de nuvem: varredura diária de postura via API, além de cada alteração de IaC
Fora do escopo: páginas hospedadas pelo processador de pagamentos (proibido pelo contrato), gateway de API do parceiro
```

**2. Posicione os scanners.** Um scanner interno na VLAN de servidores, um mecanismo remoto na rede virtual da nuvem e uma varredura externa feita por um provedor fora da rede. Uma regra de firewall permite que o endereço do scanner acesse portas de gerenciamento nos alvos e registra as conexões.

**3. Adicione verificações ao pipeline.** A configuração CI interrompe um build quando um achado crítico de SCA tem correção disponível e avisa sobre achados médios.

```text
# CI job (generic)
- run: sca-scan --fail-on critical --only-fixed
- run: sast-scan --baseline main --fail-on high
- run: iac-scan terraform/ --fail-on high
- run: image-scan registry.example/shop:$BUILD --fail-on critical
```

**4. Verifique após a aplicação de patches.** Quando uma equipe implanta uma correção, examine somente aquele ativo, compare o resultado com o anterior e encerre o achado quando o scanner deixar de identificá-lo.

```text
Achado: openssl 1.1.1k em web-04 (CVE-2021-3711)
Nova varredura 2026-11-23 02:40: pacote openssl 3.0.13 instalado -> RESOLVIDO
```

**5. Consulte a SBOM.** Surge uma vulnerabilidade crítica em uma biblioteca. Pesquise no repositório de SBOMs.

```text
$ grep -l '"name": "log4j-core"' sbom/*.json
sbom/shop-2026-11-20.json
sbom/inventory-api-2026-11-18.json
```

Duas aplicações usam a biblioteca. Agora você sabe onde aplicar os patches sem examinar todo o ambiente.

### Tabela de planejamento

| Decisão | Perguntas |
| --- | --- |
| Escopo | O que está incluído e excluído? Quem aprovou? |
| Frequência | Qual é a exposição, a velocidade de mudança e o requisito normativo? |
| Janela | Quando o impacto no negócio é menor? Quem ficará de sobreaviso? |
| Posicionamento | O scanner alcança os alvos? Os firewalls o bloqueiam? |
| Intensidade | O que as verificações seguras e limites de taxa protegem? |
| Pipeline | Em qual etapa essa análise custa menos? |

:::predict O serviço de checkout fica lento durante uma varredura agendada, enquanto uma nova versão é implantada no mesmo dia. O que o responsável pela varredura deve fazer antes de retomá-la?
Pause ou reduza a varredura conforme as condições de interrupção acordadas, avise o responsável pelo serviço e registre o horário e o impacto observado. Confirme os limites de concorrência e de solicitações do scanner; depois escolha uma janela de baixo impacto aprovada para o serviço de checkout. A versão nova também justifica uma verificação orientada por evento, mas ela deve usar um perfil seguro e um alvo autorizado de homologação ou produção. Verifique o alcance do scanner e o escopo antes de interpretar a ausência de resultados. Mantenha o processador de pagamentos e outros sistemas de terceiros excluídos, a menos que o contrato e o responsável autorizem explicitamente os testes. Após ajustar e executar a varredura, compare a integridade do serviço com a cobertura do scanner, documente as verificações adiadas e agende-as em vez de contar o trabalho interrompido como concluído.
:::

```oca-lab
{
  "id": "cysa-scan-plan-branch-01",
  "type": "branch",
  "title": "Retome uma varredura que causou impacto",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O tempo de resposta do checkout aumenta durante uma varredura autorizada e o responsável relata impacto para os clientes. O que o responsável pela varredura deve fazer?",
      "choices": [
        {
          "label": "Pause ou limite a taxa conforme o plano de interrupção, avise o responsável e registre o impacto.",
          "verdict": "best",
          "outcome": "O serviço é protegido e a interrupção da varredura fica documentada.",
          "explain": "A condição de interrupção acordada existe para limitar danos operacionais.",
          "next": "second"
        },
        {
          "label": "Continue na mesma taxa até que todas as verificações terminem.",
          "verdict": "avoid",
          "outcome": "O impacto para os clientes pode continuar ou aumentar.",
          "explain": "A busca por completude não justifica ignorar os controles aprovados de impacto no serviço."
        }
      ]
    },
    "second": {
      "prompt": "A varredura foi interrompida e há uma nova versão agendada. Como a avaliação restante deve ser planejada?",
      "choices": [
        {
          "label": "Marque a varredura como concluída porque o scanner gerou um relatório.",
          "verdict": "avoid",
          "outcome": "O relatório pode ocultar cobertura incompleta.",
          "explain": "Uma avaliação interrompida precisa de registros explícitos de cobertura e acompanhamento."
        },
        {
          "label": "Acorde uma janela e um perfil mais seguros, verifique o escopo e registre e execute as verificações adiadas.",
          "verdict": "best",
          "outcome": "A equipe retoma o trabalho com carga controlada e registro claro da cobertura.",
          "explain": "A varredura reagendada precisa considerar a sensibilidade do serviço e a alteração da versão."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Examinar durante o horário de pico.** Combine janelas e limites de taxa com os responsáveis pelo serviço.
- **Deixar que firewalls ocultem alvos.** Um scanner mal posicionado pode produzir um relatório tranquilo e falsa confiança.
- **Interromper builds por qualquer achado médio.** As equipes podem contornar a barreira. Interrompa pelos problemas importantes e acompanhe os demais.
- **Não ter SBOM ou inventário.** Sem isso, não é possível localizar sistemas afetados quando uma falha de biblioteca é anunciada.
- **Examinar terceiros sem permissão.** Consulte contratos e a política do provedor.
- **Nunca verificar as correções.** Um chamado encerrado é uma afirmação. Uma nova varredura é uma evidência.
:::

:::exam-lens Foco do exame
- Crie um plano de varredura com escopo, frequência, janela, posicionamento e intensidade.
- Explique em que etapa do pipeline cada tipo de varredura se encaixa.
- Descreva por que a correção deve ser seguida por uma varredura de verificação.
- Reconheça como firewalls, largura de banda e sensibilidade afetam os resultados.
- Identifique limites legais e contratuais para varreduras.
:::

## Resumo

- Escopo, agenda, posicionamento e intensidade devem ser documentados, aprovados e vinculados ao risco.
- Varreduras acionadas por eventos complementam as agendadas.
- Antecipe as verificações: SAST, SCA, imagem, IaC e DAST na etapa de menor custo.
- Uma SBOM transforma uma CVE de biblioteca em uma busca rápida.
- Verifique cada correção com uma nova varredura.
