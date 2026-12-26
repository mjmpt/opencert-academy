---
id: netp-l-5.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.1]
lang: pt-br
title: "A metodologia de solução de problemas"
summary: "O método de solução de problemas de rede em sete etapas: identificar o problema, estabelecer e testar uma hipótese, planejar e aplicar a correção, verificar o funcionamento completo e documentar o que foi encontrado, com técnicas práticas para cada etapa."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/baseline
    title: "Baseline (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["baseline"]
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration management (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ipconfig"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Técnico reinicia switch core antes de checar cabo de patch solto
Na segunda-feira, às 08:30, a central de suporte recebe 15 chamados em dez minutos: "A Internet não funciona". Um técnico júnior começa a reiniciar o switch central, o que derruba todas as ligações telefônicas do prédio e não resolve o problema. O engenheiro sênior o interrompe e conduz um método: quem exatamente está afetado, o que mudou, o que as evidências mostram e qual é o teste menos disruptivo. O problema acaba sendo um servidor DNS que ficou sem espaço em disco durante a noite. Esta lição trata do método estruturado que evita o palpite.
:::

## Seguir os sete passos da metodologia CompTIA

### As sete etapas

A metodologia de solução de problemas da CompTIA para redes segue estas etapas, em ordem:

1. **Identificar o problema**
   - Reunir informações: mensagens de erro, logs, alertas de monitoramento.
   - **Perguntar aos usuários**: o que exatamente falha, desde quando, para quem, de onde.
   - **Identificar os sintomas** e **verificar se algo mudou** (alterações, atualizações, novos dispositivos, clima, eventos de energia).
   - **Reproduzir o problema** sempre que possível.
   - **Tratar vários problemas separadamente**: um único chamado pode esconder dois problemas.
2. **Estabelecer uma hipótese de causa provável**
   - **Questionar o óbvio** (está ligado na tomada, o serviço está em execução?).
   - Escolher uma abordagem: **de cima para baixo** ou **de baixo para cima** pelas camadas OSI, ou **dividir para conquistar** (começar no meio, por exemplo com um ping, e subir ou descer conforme o resultado).
   - Considerar várias causas possíveis.
3. **Testar a hipótese para determinar a causa**
   - Se a hipótese for confirmada, definir os próximos passos para corrigi-la.
   - Se não for, estabelecer uma nova hipótese ou **escalar**.
4. **Estabelecer um plano de ação** para resolver o problema e identificar os possíveis efeitos (indisponibilidade, outros usuários, aprovação de mudança).
5. **Aplicar a solução ou escalar** quando necessário.
6. **Verificar o funcionamento completo do sistema** e, quando aplicável, **implementar medidas preventivas**.
7. **Documentar os achados, as ações, os resultados e as lições aprendidas.**

### Comparação das abordagens

| Abordagem | Como funciona | Quando é adequada |
|---|---|---|
| De baixo para cima (OSI 1 a 7) | Verificar cabos e luzes, depois endereçamento, depois serviços | Problemas físicos são prováveis, como em uma instalação nova |
| De cima para baixo (OSI 7 a 1) | Começar pela aplicação e descer | Uma aplicação falha, as outras funcionam |
| Dividir para conquistar | Começar na camada 3 ou 4 com ping ou teste de porta | Redução rápida do escopo em redes grandes |
| Seguir o caminho | Rastrear salto a salto do cliente até o servidor | Problemas de roteamento e de WAN |
| Comparar com um sistema que funciona | Encontrar a diferença | Um usuário ou site falha, os outros funcionam |

### Perguntas de escopo que reduzem o problema rapidamente

- **Um usuário, um grupo ou todos?** Um usuário aponta para o dispositivo ou para a sua porta; uma VLAN inteira aponta para o switch ou para o gateway; todos apontam para um serviço compartilhado ou para o link de Internet.
- **Uma aplicação ou todas?** Todas as aplicações falhando sugere a rede; uma só sugere o serviço.
- **Desde quando?** Relacione o horário com mudanças, logs e monitoramento.
- **Por nome ou por IP?** Se `ping 10.0.5.30` funciona e `ping fileserver` não, verifique o DNS.

### Ferramentas nos primeiros minutos

`ipconfig /all` ou `ip addr`, `ping`, `tracert` ou `traceroute`, `nslookup` ou `dig`, o painel de monitoramento, os chamados de mudança recentes e os logs dos dispositivos. Mais ferramentas são vistas na lição sobre ferramentas de solução de problemas.

### Perguntas que descobrem o que mudou

"Algo mudou?" costuma receber a resposta "não". Perguntas melhores geram respostas melhores: você instalou ou atualizou algo? Mudou de mesa ou conectou um dispositivo novo? O problema começou depois de uma reinicialização, de uma queda de energia ou de uma tempestade? Acontece em determinado horário do dia? Acontece também em casa? Cruze as respostas com o registro de mudanças, o histórico de atualizações e os gráficos de monitoramento da mesma janela de tempo.

```oca-lab
{
  "id": "netp-l-5-1-troubleshooting-steps",
  "type": "branch",
  "title": "Aplicar a metodologia de diagnóstico CompTIA",
  "prompt": "Uma estação do financeiro perde acesso ao portal de cobrança após patches matinais.",
  "trademark": "Laboratório simulado no navegador alinhado aos tópicos do exame CompTIA Network+ (N10-009). CompTIA e Network+ são marcas registradas da CompTIA, Inc. A OpenCert Academy não é afiliada à CompTIA.",
  "start": "identify",
  "nodes": {
    "identify": {
      "prompt": "O que fazer antes de alterar configurações de switch ou firewall?",
      "choices": [
        {
          "label": "Identificar o escopo, ouvir usuários e checar mudanças recentes",
          "next": "verify",
          "verdict": "best",
          "outcome": "Você descobre que só uma sub-rede perdeu DNS após a mudança",
          "explain": "O passo 1 reúne fatos antes de formular hipóteses."
        },
        {
          "label": "Reiniciar imediatamente o roteador core sem coletar dados",
          "verdict": "avoid",
          "outcome": "Causa queda maior e apaga logs voláteis",
          "explain": "Pular a identificação gera indisponibilidade desnecessária."
        }
      ]
    },
    "verify": {
      "prompt": "Após a correção pontual, o portal voltou. Como encerrar o chamado?",
      "choices": [
        {
          "label": "Verificar funcionamento total, aplicar prevenção e documentar achados",
          "verdict": "best",
          "outcome": "Regressões são descartadas e a causa raiz fica registrada",
          "explain": "Passos finais confirmam recuperação e preservam conhecimento."
        },
        {
          "label": "Fechar o chamado sem testar outros equipamentos afetados",
          "verdict": "avoid",
          "outcome": "Correções parciais deixam hosts ainda sem acesso",
          "explain": "Verifique sempre a operação completa e documente."
        }
      ]
    }
  }
}
```

## Estabelecer hipóteses, isolar variáveis e documentar correções

O engenheiro sênior explica passo a passo a interrupção de segunda-feira:

1. **Identificar**: chegam chamados de usuários de todas as VLANs. Eles dizem que as páginas web não carregam, mas as chamadas do Teams funcionam. O monitoramento mostra utilização normal do link de Internet. O registro de mudanças não mostra nada no fim de semana, mas o alerta de disco do servidor DNS disparou às 03:12.
2. **Hipótese**: como as chamadas, que usam endereços IP já conhecidos, funcionam e a navegação web falha, a resolução de nomes é uma causa provável. Use dividir para conquistar nas camadas 3 e 7:

```
C:\> ping 8.8.8.8
Reply from 8.8.8.8: bytes=32 time=12ms TTL=117
C:\> ping www.example.com
Ping request could not find host www.example.com.
C:\> nslookup www.example.com 10.0.5.10
*** dns1.corp.example can't find www.example.com: Server failed
```

3. **Testar**: a conectividade IP funciona; as consultas DNS ao servidor interno falham. A hipótese está confirmada. No servidor DNS, o volume de logs está cheio e o serviço DNS parou.
4. **Planejar**: liberar espaço em disco movendo os logs antigos e reiniciar o serviço DNS; o impacto é mínimo porque o DNS já está parado. Não é necessária aprovação de mudança para a correção de emergência; registre-a como mudança emergencial.
5. **Aplicar**: logs arquivados, serviço reiniciado.
6. **Verificar**: os usuários voltam a navegar; o monitoramento mostra os tempos de resposta do DNS normais. **Medidas preventivas**: rotação de logs configurada, alerta de disco encaminhado ao celular do plantão em vez de uma caixa de e-mail não lida, e um segundo servidor DNS adicionado às opções do DHCP.
7. **Documentar**: o chamado registra os sintomas, os testes, a causa, a correção e os acompanhamentos.

Reiniciar o switch central teria causado uma nova interrupção sem tocar na causa real.

Teste apenas uma hipótese por mudança para identificar a causa raiz real.

:::predict Após verificar o funcionamento total do sistema, qual é o último passo da metodologia CompTIA?
Documentar achados, ações tomadas e resultados para futuras ocorrências.
:::

:::warning Evitar alterar vários parâmetros de configuração ao mesmo tempo
- **Pular direto para a correção.** Reiniciar ou reconfigurar sem uma hipótese pode criar novos problemas.
- **Não perguntar o que mudou.** A maioria das interrupções segue uma mudança, uma atualização ou um evento.
- **Testar várias mudanças ao mesmo tempo.** Você não saberá qual delas ajudou. Mude uma coisa por vez.
- **Não verificar com os usuários.** A correção pode resolver o sintoma para você, mas não para eles.
- **Ausência de documentação.** O mesmo problema volta e o próximo técnico começa do zero.
- **Escalar tarde demais ou sem informações.** Escale com as evidências que você coletou.
- **Corrigir o sintoma e fechar o chamado.** Reiniciar um serviço pode restaurá-lo hoje, enquanto a causa, como um disco cheio ou um vazamento de memória, volta na semana seguinte. Registre as ações preventivas e abra um registro de problema quando a causa não for totalmente eliminada.
:::

:::exam-lens Ordenar passos de diagnóstico e evitar reinícios precipitados
- Coloque as sete etapas de solução de problemas em ordem e identifique a qual etapa pertence uma ação descrita.
- Escolha entre a abordagem de cima para baixo, de baixo para cima ou dividir para conquistar para um cenário.
- Identifique boas perguntas para delimitar um problema e descobrir o que mudou.
- Explique a verificação, as medidas preventivas e a documentação.

Pontos principais:

- Identifique o problema, formule uma hipótese, teste, planeje, aplique ou escale, verifique e documente.
- Delimite o problema: quem, o quê, desde quando, o que mudou.
- Use abordagens baseadas em OSI ou dividir para conquistar para reduzir a causa.
- Mude uma coisa por vez e verifique com os usuários.
- Documente para que a correção e as lições sobrevivam.
:::
