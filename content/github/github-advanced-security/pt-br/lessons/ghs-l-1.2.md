---
id: ghs-l-1.2
exam: github-advanced-security
lang: pt-br
title: "Aplicando SDLC seguro e estratégias preventivas versus baseadas em portões"
summary: "Projete controles shift-left entre escrita de código, pull requests e merges equilibrando bloqueios preventivos de push e PR contra detecção pós-merge e fluxos baseados em portões."
---

:::brief Retrospectiva de engenharia pós-incidente
Durante uma release trimestral, um desenvolvedor enviou acidentalmente uma senha de banco de dados de staging para uma branch de feature, corrigiu em um commit seguinte e fez merge do pull request. Como a equipe revisava alertas pós-merge do secret scanning apenas uma vez por semana, a credencial permaneceu no histórico do Git por cinco dias antes de um analista de incidentes percebê-la. Enquanto isso, outra equipe configurou verificações bloqueantes rígidas para todo aviso de lint de baixa severidade, travando hotfixes urgentes e levando engenheiros a pedir exceções administrativas.
:::

## Mapeando controles de segurança para o SDLC

Um **ciclo de vida de desenvolvimento de software seguro (SDLC)** incorpora verificações em todas as etapas do desenvolvedor em vez de tratar a segurança como uma auditoria manual logo antes da implantação em produção. No GitHub, cada etapa corresponde a mecanismos distintos com diferentes latências de feedback e custos de remediação:

1. **Escrita e commit local**: Desenvolvedores configuram `.gitignore`, hooks de pre-commit e verificações na IDE, evitando colocar tokens em arquivos-fonte, testes ou definições de workflow. Hooks locais ajudam a capturar erros cedo, mas podem ser ignorados com `--no-verify`, portanto as organizações não podem depender apenas de verificações no cliente.
2. **Push para o remoto (`git push`)**: O **Push protection** avalia commits no servidor antes de atualizar referências no GitHub. Bloquear um segredo nesse ponto impede que a credencial entre no histórico remoto do Git, eliminando a necessidade de rotacionar uma chave exposta ou reescrever o histórico de commits com `git filter-repo`.
3. **Pull request e merge (`pull_request`)**: **Varreduras do CodeQL em pull requests**, verificações da **Dependency Review Action** e **branch rulesets** inspecionam apenas as alterações introduzidas pela branch antes que o código chegue à `main`. Bloquear um merge quando um pull request adiciona uma biblioteca com vulnerabilidade crítica ou uma injeção de SQL de alta severidade mantém a `main` limpa.
4. **Pós-merge e monitoramento contínuo**: Execuções agendadas do **CodeQL**, **secret scanning** histórico e **Dependabot alerts** capturam CVEs recém-divulgados e novos padrões de segredos em código que parecia seguro no momento do merge.

Deslocar a segurança para a esquerda (shift-left) reduz tanto o esforço de engenharia quanto o raio de impacto de incidentes. Remover um segredo antes que `git push` tenha sucesso leva trinta segundos; revogar uma chave de produção vazada, auditar logs na nuvem, limpar o histórico do Git em clones de desenvolvedores e encerrar um chamado de incidente aberto pode levar horas.

## Estratégias preventivas versus baseadas em portões

Arquitetos de segurança escolhem entre controles **preventivos (prevention-first)**, que barram alterações arriscadas antes que entrem em uma branch ou repositório, e fluxos **baseados em portões / detecção (gate-based / detection)**, que permitem que commits ou builds avancem enquanto sinalizam achados para revisão ou bloqueiam apenas em portões de release. Nenhum modelo serve cegamente para todo código; impor bloqueios rígidos de merge em regras ruidosas e mal calibradas destrói a confiança dos desenvolvedores, enquanto depender exclusivamente de alertas passivos deixa branches de produção expostas.

| Dimensão da estratégia | Controles preventivos | Controles baseados em portões e detecção |
|---|---|---|
| **Mecanismos principais** | Push protection, bloqueio rígido do Dependency Review em PR, branch rulesets exigindo checks do CodeQL em PR | Alertas pós-merge de segredos, varreduras agendadas do CodeQL, Dependabot alerts, portões manuais de revisão de segurança |
| **Ponto de execução** | Antes que o commit seja aceito (`git push`) ou antes do merge do PR | Depois que o código entra na branch, ou em checkpoints agendados/de release |
| **Custo de remediação** | Muito baixo (o segredo nunca entra no histórico remoto; o pacote ruim nunca entra via merge) | Moderado a alto (exige rotação de chaves, limpeza de histórico ou PR de hotfix) |
| **Impacto de falsos positivos** | Atrito alto se mal calibrado (bloqueia o fluxo do desenvolvedor imediatamente) | Baixo atrito imediato, maior backlog de alertas se não revisado |
| **Melhor aplicação** | Regras de alta confiança: tokens secretos de parceiros, CVEs críticos, licenças proibidas, consultas CodeQL de alta precisão | Pacotes de regras exploratórias, limpeza de dívida legada, CVEs recém-divulgados em dependências existentes |

:::exam-lens Escolhendo o controle certo para o risco
Na GH-500, procure sinais sobre **confiança** e **raio de impacto**. Verificações de alta confiança com consequências irreversíveis, como chaves de API de parceiros hardcoded entrando no histórico do Git, exigem bloqueio **preventivo** via push protection. Dívida técnica legada ampla ou regras informativas ruidosas devem rodar primeiro em modo de **detecção/consultivo** (ou limitadas apenas a novos diffs de PR) enquanto as equipes reduzem os alertas existentes por meio de Security campaigns.
:::

## Impondo portões de pull request sem bloquear dívida legada

Equipes que adotam o GitHub Code Security em um monólito de dez anos frequentemente hesitam em habilitar verificações de status obrigatórias porque o repositório já acumula 400 alertas do CodeQL ou 30 pacotes desatualizados. O GitHub resolve essa tensão avaliando **diffs de pull request** em vez de falhar um PR por problemas preexistentes em linhas intocadas:

- **CodeQL em pull requests**: Por padrão, a análise do CodeQL em pull requests relata e falha verificações de status com base em **novos alertas introduzidos no pull request** (e alertas cuja severidade atinge o limite configurado nas definições do CodeQL do repositório, como `Critical and High` ou `All`), em vez de bloquear um desenvolvedor que está corrigindo um bug não relacionado.
- **Dependency Review Action**: Inspeciona o delta entre a branch base e a branch head em `package-lock.json`, `pom.xml`, `go.sum` ou outros manifestos. Um pull request falha apenas quando o diff **adiciona ou atualiza** uma dependência com vulnerabilidade ou licença proibida.
- **Repository rulesets**: Substituem regras legadas de proteção de branch por **rulesets** composicionais de organização ou repositório que exigem verificações de status específicas (como `CodeQL` ou `Dependency Review`) e limites de alertas de code scanning antes do merge para branches protegidas como `main` ou `release/*`.

Abaixo está um padrão prático de workflow do GitHub Actions que impõe portões de segurança pré-merge em `pull_request` restringindo falhas a riscos altos e críticos:

```yaml
name: PR Security Gates
on:
  pull_request:
    branches: [ main ]

permissions:
  contents: read
  pull-requests: write
  security-events: read

jobs:
  dependency-gate:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v4
      - name: Check added dependencies and licenses
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          deny-licenses: GPL-3.0, AGPL-3.0
```

:::warning Bypasses do push protection sem governança
Habilitar o push protection sozinho não garante zero segredos vazados se qualquer desenvolvedor com acesso de escrita puder clicar em **bypass** sem supervisão. Combine o push protection preventivo com **delegated bypass** para que pushes rotineiros continuem rápidos enquanto exceções exigem aprovação de revisores ou equipes de segurança designadas.
:::

## Equilibrando atrito e cobertura entre equipes

Ao implantar práticas de SDLC seguro em uma organização, meça tanto os **bloqueios preventivos** quanto a **velocidade de remediação de alertas** no **Security Overview**:

- **Cobertura de habilitação**: Acompanhe quais repositórios têm push protection, Dependabot security updates e CodeQL habilitados, priorizando serviços expostos à internet e repositórios com dados regulados.
- **Taxa de bypass e falsos positivos**: Nas métricas de secret scanning do Security Overview, monitore com que frequência os desenvolvedores fazem bypass do push protection e por qual motivo (`false_positive`, `used_in_tests` ou `will_fix_later`). Um pico de bypasses por `false_positive` em um padrão personalizado indica que o padrão precisa de regras de contexto mais rígidas antes de continuar em modo bloqueante.
- **Tempo médio para remediar (MTTR)**: Compare quão rápido as equipes fecham alertas recém-introduzidos versus alertas de backlog histórico. Se os checks de PR bloqueiam novas falhas de forma limpa enquanto as Security campaigns atacam os 20 principais alertas legados por sprint, tanto a velocidade quanto a postura de segurança melhoram juntas.

:::predict Preveja antes de conferir: uma equipe habilita `actions/dependency-review-action@v4` com `fail-on-severity: high` em `pull_request`, e um desenvolvedor abre um PR modificando `README.md` em um repositório que já possui 15 Dependabot alerts de severidade high em `package-lock.json`. O job do Dependency Review vai falhar esse PR?
Não. O Dependency Review avalia as **alterações de dependências (delta)** introduzidas pelo pull request em relação à branch de destino. Como `README.md` não introduz alterações vulneráveis em manifestos ou lockfiles, a verificação do PR passa, mantendo a dívida existente no backlog desacoplada de entregas de funcionalidades não relacionadas.
:::

## Laboratório de decisão: selecionando controles de SDLC por carga de trabalho

Use a árvore de decisão abaixo para escolher o equilíbrio certo entre bloqueios preventivos e detecção baseada em portões em diferentes cenários de engenharia.

```oca-lab
{
  "id": "ghs-l-1-2-sdlc-strategy",
  "type": "branch",
  "title": "Seletor de estratégia de SDLC para equipes de engenharia",
  "prompt": "Avalie cada cenário de repositório e escolha a estratégia de controle do GitHub que previne vazamentos reais sem travar trabalhos de engenharia não relacionados.",
  "trademark": "Cenário ilustrativo de fluxo de segurança baseado na documentação do GitHub. GitHub é uma marca comercial da GitHub, Inc. A OpenCert Academy não é afiliada nem endossada pelo GitHub.",
  "start": "payments-repo",
  "nodes": {
    "payments-repo": {
      "prompt": "Cenário 1: Um microsserviço de pagamentos teve um token de staging enviado por push para uma branch de feature e removido depois em um segundo commit. Qual controle impede que a credencial entre no histórico remoto do Git?",
      "choices": [
        {
          "label": "Habilitar o GitHub Secret Protection com push protection no repositório.",
          "verdict": "best",
          "outcome": "Bloqueio preventivo de segredos aplicado",
          "explain": "O push protection inspeciona pushes no servidor antes de atualizar referências remotas, barrando segredos de parceiros e genéricos antes que entrem no histórico do Git.",
          "next": "legacy-monolith"
        },
        {
          "label": "Agendar uma revisão semanal no Security Overview dos alertas pós-merge de secret scanning.",
          "verdict": "avoid",
          "outcome": "Exposição pós-merge permanece",
          "explain": "Alertas pós-merge detectam segredos vazados apenas depois que o commit já foi armazenado no histórico do Git, exigindo rotação de credenciais e limpeza de histórico."
        }
      ]
    },
    "legacy-monolith": {
      "prompt": "Cenário 2: Um monólito legado em Java tem 250 alertas existentes do CodeQL e 18 Dependabot alerts abertos. A liderança quer bloquear novas falhas de alta severidade em pull requests sem congelar todas as correções de bugs hoje. O que você deve configurar?",
      "choices": [
        {
          "label": "Exigir análise do CodeQL em PR (bloqueando apenas novos alertas high/critical) e Dependency Review Action em pull requests, organizando a dívida legada em uma Security campaign.",
          "verdict": "best",
          "outcome": "Portões de PR com escopo no delta combinados com remediação em campanha",
          "explain": "As verificações de PR avaliam alterações introduzidas pelo diff do PR, prevenindo regressões sem bloquear correções não relacionadas, enquanto Security campaigns eliminam alertas existentes."
        },
        {
          "label": "Bloquear todo pull request no repositório sempre que existir qualquer alerta aberto do Dependabot ou do CodeQL na branch padrão.",
          "verdict": "avoid",
          "outcome": "O desenvolvimento para por causa de backlog não relacionado",
          "explain": "Bloquear todos os PRs por dívida preexistente da branch padrão trava correções urgentes e pressiona as equipes a desabilitar as verificações."
        }
      ]
    }
  }
}
```

## Aplicando as lições da retrospectiva

Voltando ao incidente da release trimestral, duas mudanças concretas eliminam ambos os modos de falha:

- **Pare segredos na porta**: Habilite o **push protection** para que uma senha de banco de staging ou chave de API seja rejeitada antes que o primeiro commit saia da estação de trabalho do desenvolvedor, em vez de esperar dias por uma revisão de alertas pós-merge.
- **Restrinja portões de PR a diffs e severidades de alto sinal**: Exija verificações do CodeQL em PR e `actions/dependency-review-action` com severidade `high` ou `critical` por meio de repository rulesets, gerenciando achados informativos de menor severidade e dívida histórica por meio de varreduras agendadas e Security campaigns.
