---
id: ccst-l-6.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-6.3
lang: pt-br
title: Segurança sem fio em um roteador doméstico
summary: Configurar a segurança sem fio básica em um roteador doméstico comparando WPA, WPA2 e WPA3 nos modos Personal e Enterprise.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc8446.txt
  title: Transport Layer Security Protocol Version 1.3 (RFC 8446)
  checked: 2026-12-09
  expect:
  - Transport Layer Security
  - TLS 1.3
- url: https://www.rfc-editor.org/rfc/rfc2131.txt
  title: Dynamic Host Configuration Protocol (RFC 2131)
  checked: 2026-12-09
  expect:
  - Dynamic Host Configuration Protocol
  - subnet mask
- url: https://www.wireshark.org/docs/wsug_html_chunked/ChapterCapture.html
  title: Capturing Live Network Data (Wireshark User Guide)
  checked: 2026-12-09
  expect:
  - Capturing live network data
  - capture engine
  - network interfaces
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
Uma família instala um novo roteador, mantém o nome de rede de fábrica e compartilha uma única senha curta anotada na etiqueta anos atrás. Vizinhos veem a rede em toda busca. Um tablet de visitante e um notebook corporativo disputam a mesma credencial. As telas do roteador doméstico parecem simples para o consumidor, porém cada escolha carrega peso de protocolo: fraquezas do WPA legado, segredos compartilhados do WPA2 Personal, Simultaneous Authentication of Equals do WPA3 Personal e variantes Enterprise apoiadas por servidores de autenticação. Fundamentos aplicados de forma deliberada encerram a maioria dos incidentes sem fio domésticos antes que comecem, desde atritos no compartilhamento de senha até um estranho na LAN.
:::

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
Auditoria sem fio no Windows
netsh wlan show interfaces
netsh wlan show profiles

Lista de verificação da configuração do roteador
Firmware atualizado
WPA3 Personal ou modo de transição WPA3
Frase secreta longa e exclusiva registrada no gerenciador
PIN WPS desativado
Senha de administração alterada
Rede de convidados habilitada para visitantes
```

A visão de interfaces comprova que o notebook entrou com a segurança e a taxa pretendidas. As listagens de perfis expõem redes salvas vizinhas que a conexão automática poderia preferir após deslocamentos. A lista de verificação transforma a caça por menus em resultados de política: firmware atual, modo pessoal moderno, tratamento forte do segredo compartilhado e separação de convidados. Qualquer item não marcado torna-se uma ação datada nas notas da residência em vez de uma intenção vaga.

| Modo | Credencial | Ideias principais | Cenário típico |
| --- | --- | --- | --- |
| WPA | Frase-senha compartilhada legada | Melhoria interina sobre o WEP | Evitar em novas instalações |
| WPA2 Personal | Frase-senha compartilhada PSK | AES CCMP consolidado | Contingência para dispositivos legados |
| WPA3 Personal | Frase-senha compartilhada SAE | Resistência a ataque offline, sigilo direto | Padrão doméstico moderno |
| WPA2 ou WPA3 Enterprise | 802.1X e RADIUS por usuário | Revogação individual e responsabilização | Escolas e organizações |
| Rede de convidados | Frase-senha separada | Isolamento de clientes da LAN principal | Visitantes e segregação de IoT |

### Conecte dispositivos antigos a uma rede doméstica

Faça a alteração por uma conexão local confiável e primeiro atualize o firmware do roteador pelo processo oferecido pelo fornecedor. Troque a senha de administração de fábrica e confirme que a administração remota está limitada ao caminho local pretendido. Em seguida, selecione o modo sem fio mais forte compatível com os dispositivos da casa. WPA3 Personal usa SAE e oferece mais resistência a tentativas de adivinhação offline do que os modos pessoais mais antigos. Um modo de transição pode dar suporte a um dispositivo antigo durante a migração, mas mantém um limite de compatibilidade que deve ter um responsável e uma condição de encerramento.

Escolha uma frase-senha longa e exclusiva e guarde-a no gerenciador de senhas da casa. Desative o PIN de WPS, pois ele cria um caminho de ingresso desnecessário para essa configuração. Coloque visitantes na rede de convidados e verifique se o isolamento funciona como esperado. Um nome de rede separado, por si só, não comprova a separação. Use as configurações de convidados do roteador e teste, a partir de um dispositivo convidado, se os dispositivos dos moradores podem ser acessados. Mantenha os dispositivos de trabalho e de IoT nos segmentos recomendados pelo fornecedor do roteador e pela política da casa.

Verifique o resultado em cada dispositivo. Confira o modo de segurança da conexão, se o cliente o informar, confirme o acesso à internet e teste os serviços locais necessários, como uma impressora, a partir do segmento apropriado. Reinicie o roteador durante uma janela planejada e confirme que as configurações persistiram. Registre a versão do firmware, o modo de rede, as configurações de convidados e a exceção para o dispositivo antigo. Se o dispositivo antigo não aceitar o modo selecionado, substitua-o ou adote um plano de compatibilidade com prazo definido, em vez de enfraquecer toda a rede indefinidamente. Troque a frase-senha compartilhada após uma divulgação ou uma mudança de moradores que exija remover o acesso.

### Verifique a rede após a alteração do roteador

A tela do roteador pode mostrar um modo selecionado sem comprovar que todos os clientes negociaram esse modo. Verifique os detalhes de conexão de cada dispositivo quando estiverem disponíveis e anote os clientes que permanecerem em um modo de compatibilidade. Teste um dispositivo convidado na rede de convidados para confirmar que ele não consegue acessar os dispositivos dos moradores quando o isolamento é esperado. Teste os serviços necessários, como impressão, a partir do segmento destinado aos moradores, para que uma alteração de segurança não interrompa silenciosamente uma necessidade da casa. Se o roteador não oferecer o isolamento solicitado, documente a limitação e escolha uma alternativa compatível.

Trate a frase-senha sem fio como uma credencial compartilhada com ciclo de vida. Guarde-a em um gerenciador de senhas, compartilhe-a por um método aprovado pela casa e troque-a após suspeita de divulgação ou mudança de moradores que exija remover o acesso. A troca afeta todos os clientes no modo Personal, então planeje a atualização e verifique a reconexão em vez de deixar dispositivos antigos em uma alternativa insegura. O modo Enterprise pode revogar o acesso de uma pessoa sem afetar as demais, mas exige infraestrutura de identidade e configuração que muitos roteadores domésticos não oferecem. Escolha um método compatível com os recursos reais, em vez de selecionar no menu um modo sem suporte.

:::predict Um roteador doméstico oferece WPA3 Personal, WPA2 e um PIN de WPS habilitado. Os dispositivos mais novos da casa aceitam WPA3, mas um dispositivo antigo exige uma migração por etapas. O que o responsável deve configurar primeiro?
Use WPA3 Personal onde houver suporte ou o modo de transição WPA3 do roteador durante a migração planejada, defina uma frase-senha longa e exclusiva e desative o PIN de WPS. Verifique se cada cliente se conecta com o modo pretendido e transfira os convidados para a rede isolada de convidados. Mantenha documentada a exceção do dispositivo antigo e remova o modo de compatibilidade quando esse dispositivo for substituído.
:::

:::warning Armadilhas comuns
- Deixar o WPS PIN ativado em um roteador doméstico voltado para a internet.
- Compartilhar uma única frase-senha curta entre convidados, inquilinos e antigos ocupantes por anos.
- Escolher o modo de transição WPA3 para sempre sem um plano de migração.
- Tratar o modo Enterprise como uma opção de frase-senha doméstica mais forte.
- Colar a senha de administrador no roteador em vez de usar um gerenciador.
:::

:::exam-lens Foco no exame
- O WPA2 Personal usa PSK compartilhada com AES CCMP.
- O WPA3 Personal usa troca de chaves SAE.
- O modo Enterprise usa autenticação 802.1X por usuário.
- Redes de convidados isolam o acesso de visitantes.
- Higiene de firmware, frase-senha e credencial administrativa completa os fundamentos.
:::

## Resumo

- A escolha do modo segue o suporte dos dispositivos e o modelo de credenciais.
- Personal atende residências. Enterprise atende organizações com RADIUS.
- A rotação acompanha eventos de exposição, não apenas calendários.
- Detalhes no cliente verificam o modo negociado após a configuração.
- Segmente convidados e dispositivos IoT frágeis de forma deliberada.
