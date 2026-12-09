---
id: ccst-l-6.3
exam: ccst-net
lang: pt-br
title: "Segurança sem fio em um roteador doméstico"
summary: "Configurar a segurança sem fio básica em um roteador doméstico comparando WPA, WPA2 e WPA3 nos modos Personal e Enterprise."
---

## Cenário

Uma família instala um novo roteador, mantém o nome de rede de fábrica e compartilha uma única senha curta anotada na etiqueta anos atrás. Vizinhos veem a rede em toda busca. Um tablet de visitante e um notebook corporativo disputam a mesma credencial. As telas do roteador doméstico parecem simples para o consumidor, porém cada escolha carrega peso de protocolo: fraquezas do WPA legado, segredos compartilhados do WPA2 Personal, Simultaneous Authentication of Equals do WPA3 Personal e variantes Enterprise apoiadas por servidores de autenticação. Fundamentos aplicados de forma deliberada encerram a maioria dos incidentes sem fio domésticos antes que comecem, desde atritos no compartilhamento de senha até um estranho na LAN.

## O que você precisa saber

### Gerações do WPA em termos diretos

O WPA surgiu como uma emenda interina de segurança sobre limitações de hardware sem fio antigo, melhorando o projeto quebrado do Wired Equivalent Privacy por meio de gerenciamento de chaves mais forte e verificações de integridade. O WPA2 trouxe o projeto completo do IEEE 802.11i baseado em criptografia AES com modo contador e protocolo de autenticação de mensagem por encadeamento de blocos de cifra, geralmente conhecido como CCMP. O WPA2 Personal, também rotulado como PSK, deriva chaves a partir de uma frase-senha compartilhada e do nome da rede. Todo mundo que conhece a frase-senha pode entrar e todos compartilham uma única credencial, o que torna a revogação trabalhosa em casas movimentadas e pequenos escritórios.

O WPA3 Personal usa Simultaneous Authentication of Equals, uma troca de chaves autenticada por senha que resiste a ataques de dicionário offline contra handshakes capturados e oferece sigilo direto para chaves de sessão. Modos de transição WPA3 permitem que clientes antigos entrem em segmentos WPA2 da mesma rede durante a migração, trocando parte da proteção na fronteira por compatibilidade. Os Protected Management Frames são obrigatórios em projetos WPA3 e endurecimento opcional em configurações WPA2. Questões de exame esperam esses contrastes: WPA legado, WPA2 AES como padrão consolidado e WPA3 SAE como modo pessoal moderno.

Fundamentos de configuração valem para todas as gerações. Defina uma frase-senha longa e exclusiva, de preferência uma frase aleatória de várias palavras armazenada em um gerenciador de senhas. Desative modos legados de que a residência não precisa mais. Desative o cadastro via WPS PIN em roteadores domésticos voltados para a internet porque seu projeto foi atacado repetidamente. Atualize o firmware do roteador pelo caminho oficial do fabricante. Altere a senha de administração do roteador em relação aos padrões de fábrica e restrinja a administração ao lado da LAN. Cada etapa remove uma classe documentada de falhas em redes domésticas.

### Autenticação Personal versus Enterprise

O modo Personal autentica toda uma rede com um único segredo compartilhado. A simplicidade combina com residências. A fraqueza aparece quando o segredo se espalha para visitantes, inquilinos, ex-funcionários e etiquetas impressas que nunca expiram. O comprometimento da frase-senha compromete o acesso de todos até a rotação, e a rotação exige alterar todos os dispositivos. Não existe responsabilização por usuário no modo Personal. Comprometimentos em pequenos escritórios muitas vezes começam anos depois que uma frase-senha foi colada com fita sob uma mesa.

O modo Enterprise substitui o segredo compartilhado por autenticação IEEE 802.1X contra um servidor RADIUS, comumente apoiado por um diretório. Cada usuário ou dispositivo apresenta credenciais individuais ou certificados, recebe chaves de sessão exclusivas e pode ser revogado sem afetar ninguém mais. Escolas, empresas e hospitais usam o modo Enterprise por essa granularidade. O esforço de implantação aumenta: servidor de autenticação, certificados, perfis de cliente e solução de problemas para configurações do suplicante. Um roteador doméstico só suporta o modo Enterprise quando a residência opera a infraestrutura de identidade de apoio.

Redes de convidados separam visitantes dos recursos dos proprietários no roteador com configurações de clientes isolados quando suportadas. Faixas e dispositivos de Internet das Coisas com interfaces de gerenciamento frágeis frequentemente precisam de redes segregadas segundo orientação do fabricante. O posicionamento em segmentos segue a mesma lógica de firewall das LANs cabeadas. Os nomes dos menus do roteador variam conforme o fabricante. As perguntas de política permanecem constantes: quem pode entrar, com qual credencial, em qual segmento e por quanto tempo.

### Uma sequência segura de configuração doméstica

A sequência importa durante a configuração. Conecte por cabo sempre que possível. Entre com a credencial de administração alterada. Atualize o firmware antes do ajuste fino sem fio. Escolha WPA3 Personal quando todo cliente suportar, ou modo de transição WPA3 durante uma migração em etapas, recorrendo ao WPA2 AES apenas para um dispositivo legado documentado. Defina a frase-senha longa. Confirme os Protected Management Frames quando oferecidos. Desative o WPS PIN. Renomeie a rede afastando-a de padrões de modelo e endereço que anunciam o hardware. Registre as configurações no gerenciador de senhas da residência em vez de anotar em papel colado no roteador.

A verificação segue cliente por cliente. Conecte cada dispositivo da residência. Confirme o modo de segurança negociado nos detalhes do cliente quando exibido. Teste a alcançabilidade da internet. Teste o caminho até uma impressora local ou dispositivo de mídia. Conecte um dispositivo visitante à rede de convidados e confirme que os dispositivos dos proprietários permanecem invisíveis conforme planejado. Reinicie o roteador uma vez e confirme que as configurações persistem. Anote o contato de suporte e a versão de firmware na documentação da residência. A sequência leva minutos e evita a deriva lenta para a segurança de bilhete colado.

Gatilhos de rotação merecem eventos reais em vez de superstição de calendário. Rotacione a frase-senha após suspeita de divulgação, saída de um morador que deve perder acesso, perda de um dispositivo com a credencial salva ou qualquer restauração do roteador aos padrões de fábrica. O modo Enterprise revoga contas individuais em vez disso. Atualizações de firmware corrigem falhas da pilha sem fio sem alterar credenciais de acesso. Backups da configuração do roteador contêm segredos em muitos projetos, portanto o armazenamento segue o mesmo cuidado das senhas.

## Como funciona na prática

Audite a postura de um roteador doméstico a partir de um notebook Windows lendo os detalhes da conexão sem fio associada e, em seguida, aplique a sequência de configuração pelas páginas de administração do roteador.

```
Windows wireless audit
netsh wlan show interfaces
netsh wlan show profiles

Router setup checklist
Firmware current
WPA3 Personal or WPA3 transition mode
Long unique passphrase recorded in manager
WPS PIN disabled
Administration password changed
Guest network enabled for visitors
```

A visão de interfaces comprova que o notebook entrou com a segurança e a taxa pretendidas. As listagens de perfis expõem redes salvas vizinhas que a conexão automática poderia preferir após deslocamentos. A lista de verificação transforma a caça por menus em resultados de política: firmware atual, modo pessoal moderno, tratamento forte do segredo compartilhado e separação de convidados. Qualquer item não marcado torna-se uma ação datada nas notas da residência em vez de uma intenção vaga.

| Modo | Credencial | Ideias principais | Cenário típico |
| --- | --- | --- | --- |
| WPA | Frase-senha compartilhada legada | Melhoria interina sobre o WEP | Evitar em novas instalações |
| WPA2 Personal | Frase-senha compartilhada PSK | AES CCMP consolidado | Contingência para dispositivos legados |
| WPA3 Personal | Frase-senha compartilhada SAE | Resistência a ataque offline, sigilo direto | Padrão doméstico moderno |
| WPA2 ou WPA3 Enterprise | 802.1X e RADIUS por usuário | Revogação individual e responsabilização | Escolas e organizações |
| Rede de convidados | Frase-senha separada | Isolamento de clientes da LAN principal | Visitantes e segregação de IoT |

## Armadilhas comuns

- Deixar o WPS PIN ativado em um roteador doméstico voltado para a internet.
- Compartilhar uma única frase-senha curta entre convidados, inquilinos e antigos ocupantes por anos.
- Escolher o modo de transição WPA3 para sempre sem um plano de migração.
- Tratar o modo Enterprise como uma opção de frase-senha doméstica mais forte.
- Colar a senha de administrador no roteador em vez de usar um gerenciador.

## Foco no exame

- O WPA2 Personal usa PSK compartilhada com AES CCMP.
- O WPA3 Personal usa troca de chaves SAE.
- O modo Enterprise usa autenticação 802.1X por usuário.
- Redes de convidados isolam o acesso de visitantes.
- Higiene de firmware, frase-senha e credencial administrativa completa os fundamentos.

## Resumo

- A escolha do modo segue o suporte dos dispositivos e o modelo de credenciais.
- Personal atende residências. Enterprise atende organizações com RADIUS.
- A rotação acompanha eventos de exposição, não apenas calendários.
- Detalhes no cliente verificam o modo negociado após a configuração.
- Segmente convidados e dispositivos IoT frágeis de forma deliberada.
