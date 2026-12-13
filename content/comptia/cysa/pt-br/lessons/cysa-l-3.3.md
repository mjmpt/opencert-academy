---
id: cysa-l-3.3
exam: cysa
lang: pt-br
title: 'Técnicas de resposta a incidentes: escopo, coleta de evidências e cadeia de custódia'
summary: Como definir o escopo de um incidente ativo, coletar evidências voláteis e não voláteis na ordem correta, verificar integridade com hashes e preservar logs e evidências da nuvem para análise posterior.
---

## Cenário

O EDR de uma empresa de engenharia alerta sobre roubo de credenciais em um servidor de arquivos às 14:05. Em minutos, o analista vê a mesma conta de administrador fazendo login em outros três servidores. A gerência quer apagar e reconstruir os servidores imediatamente “por segurança”. O analista sabe que isso destruiria as evidências necessárias para entender como o invasor entrou, quais dados acessou e se outros sistemas foram afetados. Esta lição aborda técnicas para que os responsáveis ajam rápido e preservem evidências utilizáveis.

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
14:05 EDR alert: LSASS access on FS-01 by unknown process
14:08 Pivot: same admin account (svc-backup) signed in to FS-02, APP-01, DC-02 since 13:40
14:12 Incident commander approves: isolate FS-01, FS-02, APP-01 via EDR network containment
      (DC-02 cannot be isolated without impact -> monitor closely, restrict svc-backup)
14:15 Disable svc-backup; reset its password; revoke Kerberos tickets (later krbtgt plan)
14:20 Memory capture on FS-01, FS-02, APP-01 through EDR; hashes recorded
14:50 VM snapshots of all three; SIEM export 7 days back for svc-backup and the hosts
15:30 Chain of custody form for each item:
      Item: FS-01 memory image | SHA-256: 9f2c...e1 | Collected by: A. Analyst 14:22
      Stored: evidence share \\ev01\case-2211 (restricted) | Transfers: none yet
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

## Erros comuns

- **Reiniciar ou apagar sistemas antes de coletar a memória.**
- **Analisar a evidência original** em vez de cópias verificadas.
- **Não registrar hashes ou cadeia de custódia.**
- **Definir escopo estreito**, ignorando contas e serviços de nuvem.
- **Deixar logs expirarem** durante uma investigação longa.

## Foco do exame

- Defina o escopo usando aprofundamento por indicadores, linhas do tempo e revisão de contas e rede.
- Aplique a ordem de volatilidade na coleta de evidências.
- Use hashes e cadeia de custódia para proteger a integridade.
- Escolha métodos de coleta para sistemas físicos, virtuais e na nuvem.

## Resumo

- Defina um escopo amplo e revise-o conforme novas evidências aparecem.
- Colete memória e estado da rede antes do disco e dos logs.
- Calcule hashes durante a coleta e analise cópias.
- Mantenha registros da cadeia de custódia para cada item.
- Preserve logs e evidências da nuvem antes de expirarem.
