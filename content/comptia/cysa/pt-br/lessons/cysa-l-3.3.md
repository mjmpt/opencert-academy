---
id: cysa-l-3.3
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-3.3
lang: pt-br
title: 'Técnicas de resposta a incidentes: escopo, coleta de evidências e cadeia de custódia'
summary: Como definir o escopo de um incidente ativo, coletar evidências voláteis e não voláteis na ordem correta, verificar integridade com hashes
  e preservar logs e evidências da nuvem para análise posterior.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/86/final
  title: SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)
  checked: 2026-11-24
  expect:
  - forensic
- url: https://csrc.nist.gov/glossary/term/chain_of_custody
  title: Chain of custody (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - chain of custody
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)
  checked: 2026-11-24
  expect:
  - incident response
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
O EDR de uma empresa de engenharia alerta sobre roubo de credenciais em um servidor de arquivos às 14:05. Em minutos, o analista vê a mesma conta de administrador fazendo login em outros três servidores. A gerência quer apagar e reconstruir os servidores imediatamente “por segurança”. O analista sabe que isso destruiria as evidências necessárias para entender como o invasor entrou, quais dados acessou e se outros sistemas foram afetados. Esta lição aborda técnicas para que os responsáveis ajam rápido e preservem evidências utilizáveis.
:::

## O que você precisa saber

### Definição do escopo

Definir o escopo responde: quais sistemas, contas, dados e período estão envolvidos? Técnicas:

- **Aprofundar a pesquisa por indicadores:** buscar no SIEM e no EDR a mesma conta, hash, IP, domínio ou linha de comando em todos os sistemas.
- **Montar uma linha do tempo:** ordenar eventos de todas as fontes para encontrar a primeira atividade maliciosa conhecida (paciente zero) e a mais recente.
- **Revisar atividade de contas:** logins, mudanças de privilégios, novas contas, regras de caixa de correio e chaves de API.
- **Revisar a rede:** fluxos de entrada e saída dos hosts afetados, conexões internas incomuns e volumes de dados enviados para fora.
- **Verificar o contexto dos ativos:** função de cada sistema afetado e dados que armazena.

O escopo muda quando surgem evidências. Revise-o regularmente.

### Ordem de volatilidade

Colete primeiro as evidências mais voláteis, pois desaparecem mais rapidamente:

1. Registradores e cache da CPU (raramente é prático coletá-los).
2. **Memória (RAM):** processos em execução, conexões de rede, código injetado, dados descriptografados e credenciais em uso.
3. **Estado da rede:** conexões ativas e tabelas de roteamento e ARP.
4. **Processos em execução e usuários conectados.**
5. **Arquivos temporários** e arquivos de paginação ou swap.
6. Conteúdo do **disco**.
7. **Logs remotos** e dados de monitoramento.
8. **Backups e arquivos compactados.**

Desligar uma máquina antes de capturar a memória elimina a evidência mais volátil.

### Métodos de coleta

- **Captura de memória** usando ferramentas confiáveis executadas de mídia externa ou implantadas pelo EDR.
- **Imagem de disco:** cópia bit a bit com bloqueadores de gravação para discos físicos; **snapshots** de discos em VMs e instâncias na nuvem.
- **Coleta ao vivo:** reunir por script processos, serviços, inicialização automática, conexões de rede e logs por meio do EDR.
- **Preservação de logs:** exportar dados do SIEM, firewall, proxy, DNS e logs de auditoria da nuvem antes de serem removidos pela retenção.
- **Evidências da nuvem:** criar snapshots de volumes, preservar versões de armazenamento de objetos, exportar logs de auditoria do plano de controle e registrar metadados da instância.

### Integridade e cadeia de custódia

- Calcule **hashes criptográficos** (SHA-256) de cada imagem e arquivo durante a coleta e novamente antes da análise. Hashes iguais mostram que a evidência não mudou.
- Trabalhe em **cópias**, nunca no original.
- A **cadeia de custódia** registra quem coletou cada item, quando, onde e como, quem o manuseou depois e onde está armazenado. Quebras na cadeia podem tornar a evidência inutilizável em processos legais.
- Guarde evidências em armazenamento seguro com controle de acesso.

### Considerações legais e de privacidade

Envolva o jurídico cedo se o incidente puder levar a litígio, comunicação regulatória ou investigação policial. Uma ordem de **preservação legal** pode exigir manter dados além do período normal de retenção. Respeite as regras de privacidade ao coletar dados de funcionários.

### Comparação: decisões rápidas

| Situação | Melhor escolha | Motivo |
|---|---|---|
| Host exfiltrando dados ativamente | Isolar pela rede com EDR e mantê-lo ligado | Interrompe danos e preserva a memória |
| Necessidade de evidências de uma VM na nuvem | Criar snapshots dos volumes, exportar logs e depois isolar com grupo de segurança | Preserva o estado |
| Gerência quer apagar o sistema imediatamente | Capturar memória e imagem primeiro, reconstruir depois | Preserva evidências da causa raiz |
| Logs serão sobrescritos em sete dias | Exportar agora para armazenamento de evidências | Evita perda |

### Artefatos comuns a coletar

Além de imagens de memória e disco, responsáveis coletam artefatos direcionados para responder rapidamente a perguntas específicas: logs Windows (Security, System, PowerShell Operational e Sysmon, se instalado), arquivos prefetch e shimcache que mostram execução de programas, tarefas agendadas, serviços, histórico do navegador, histórico do shell Linux (`~/.bash_history`), logs de acesso do servidor web, logs de autenticação dos provedores de identidade e logs de auditoria da nuvem, como chamadas de API do plano de gerenciamento. O EDR consegue coletar muitos desses dados de dezenas de hosts simultaneamente, ajudando a definir o escopo antes de decidir sobre imagens completas.

### Documentação durante a coleta

Mantenha um registro do caso com cada ação, o comando ou ferramenta exatos, o sistema, o horário e a pessoa. Capturas de tela de achados importantes e resultados de consultas exportados devem ficar no repositório de evidências com seus hashes. Esse registro é a base do relatório final e de qualquer processo legal.

## Como funciona na prática

```text
14:05 Alerta do EDR: acesso a LSASS em FS-01 por processo desconhecido
14:08 Investigação: mesma conta de administrador (svc-backup) entrou em FS-02, APP-01 e DC-02 desde 13:40
14:12 Comandante do incidente aprova: isolar FS-01, FS-02 e APP-01 por contenção de rede do EDR
      (DC-02 não pode ser isolado sem impacto -> monitorar de perto, restringir svc-backup)
14:15 Desativar svc-backup; redefinir sua senha; revogar tíquetes Kerberos (plano posterior para krbtgt)
14:20 Captura de memória em FS-01, FS-02 e APP-01 pelo EDR; hashes registrados
14:50 Snapshots de VM dos três; exportação do SIEM dos últimos 7 dias para svc-backup e os hosts
15:30 Formulário de cadeia de custódia para cada item:
      Item: imagem de memória de FS-01 | SHA-256: 9f2c...e1 | Coletado por: A. Analista 14:22
      Armazenado: compartilhamento de evidências \\ev01\case-2211 (restrito) | Transferências: nenhuma até agora
```

Calcule o hash de uma imagem no Windows e no Linux:

```text
PS> Get-FileHash .\FS-01-mem.raw -Algorithm SHA256
$ sha256sum fs01-disk.img
```

A linha do tempo mostra que a primeira atividade maliciosa foi um login VPN com svc-backup às 13:36, a partir de um país incomum. O escopo agora inclui a VPN e a investigação da causa raiz verifica como a senha da conta de serviço vazou.

### Equipes com recursos limitados

Equipes pequenas não conseguem criar imagens de todos os sistemas. Priorize os que têm atividade maliciosa confirmada, armazenam dados sensíveis ou podem indicar o ponto de entrada. Use a coleta ao vivo do EDR para obter rapidamente artefatos direcionados de muitos hosts e crie imagens completas somente quando necessário. Se faltarem habilidades ou ferramentas, acione cedo o contrato de resposta a incidentes.

Revise o registro do caso em cada troca de turno para que o próximo analista saiba exatamente o que foi coletado e o que ainda está pendente.

### Exemplo resolvido: preservar um conjunto restrito de evidências

Um chamado de suporte informa que uma estação financeira exibiu uma solicitação de acesso inesperada às 09:10. O endpoint permanece ligado, e o analista responsável vê um aviso de retenção do log central de identidade para a manhã seguinte. O analista abre um caso e registra o nome do host, o usuário atribuído, o fuso horário, o número do chamado e a fonte de relógio usada pelo sistema de monitoramento. Esses detalhes permitem comparar registros depois sem misturar silenciosamente horários locais e centrais.

Primeiro, o analista exporta os registros relevantes de identidade e alertas de endpoint por ferramentas aprovadas, preservando as exportações originais e anotando a janela da consulta. Como informações voláteis podem se perder ao desligar, ele contata o responsável pelo incidente e segue o procedimento aprovado de coleta da organização. Não reinicia o dispositivo para facilitar o trabalho. Um respondente qualificado coleta os dados voláteis autorizados, registra a ferramenta e os horários inicial e final e armazena o resultado no local restrito de evidências.

Para cada evidência, o registro de custódia identifica quem a coletou, quando, de qual fonte, onde foi armazenada e cada transferência posterior. Um hash criptográfico pode ajudar a mostrar que uma cópia armazenada não mudou desde a aquisição, mas não prova que a fonte original era precisa nem que a coleta foi completa. Portanto, as notas do caso devem incluir o hash e o método de aquisição.

O escopo permanece limitado à estação de trabalho e à conta identificada até que evidências relacionadas justifiquem ampliá-lo. O analista verifica se a mesma conta tem atividade de autenticação em outros ativos gerenciados e registra os resultados. Se surgir um segundo dispositivo, ele passa a ser uma atualização documentada do escopo, com registro próprio de evidências. Esse limite disciplinado mantém a investigação útil e evita afirmações sem suporte.

:::predict Uma estação de trabalho continua ligada, o usuário relata um acesso suspeito e o armazenamento central de logs vai rotacionar os registros durante a noite. Quais evidências o analista deve priorizar?
Registre o horário do incidente e a identidade do sistema, preserve imediatamente os logs centrais disponíveis e coordene a coleta de dados voláteis antes de desligar ou reiniciar, se houver autorização e capacidade na equipe. Para cada item, registre horário da coleta, coletor, fonte, método e destino. O escopo pode usar o relato do usuário, registros de autenticação, alertas de endpoint e dados de propriedade dos ativos, mas não trate um indicador como prova de que todos os dispositivos foram afetados. Calcule o hash dos arquivos adquiridos quando apropriado, mantenha os originais somente para leitura e registre a custódia de cada transferência. Se não for possível concluir a coleta com segurança, documente a limitação e escale o caso em vez de improvisar.
:::

:::warning Erros comuns
- **Reiniciar ou apagar sistemas antes de coletar a memória.**
- **Analisar a evidência original** em vez de cópias verificadas.
- **Não registrar hashes ou cadeia de custódia.**
- **Definir escopo estreito**, ignorando contas e serviços de nuvem.
- **Deixar logs expirarem** durante uma investigação longa.
:::

:::exam-lens Foco do exame
- Defina o escopo usando aprofundamento por indicadores, linhas do tempo e revisão de contas e rede.
- Aplique a ordem de volatilidade na coleta de evidências.
- Use hashes e cadeia de custódia para proteger a integridade.
- Escolha métodos de coleta para sistemas físicos, virtuais e na nuvem.
:::

## Resumo

- Defina um escopo amplo e revise-o conforme novas evidências aparecem.
- Colete memória e estado da rede antes do disco e dos logs.
- Calcule hashes durante a coleta e analise cópias.
- Mantenha registros da cadeia de custódia para cada item.
- Preserve logs e evidências da nuvem antes de expirarem.
