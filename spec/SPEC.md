# Spec (generated; do not edit)

**Painel web local para administrador operar SSH/SFTP, shell, arquivos, rede e sistema em um binário Go.**  (size L)

**Users:** operador: Administrador local autenticado que usa o painel

**Scope:** autenticação de painel por senha mestra; terminais SSH e shell local com retomada; túneis SSH locais, remotos e SOCKS5; SFTP com operações de arquivo e edição remota; gerenciador e editor de arquivos locais; scanner de rede e ferramentas de diagnóstico; informações de hardware, sistema e status do servidor; vault local de credenciais, sessões, grupos e macros; interface com abas, rotas, i18n, split view e calculadora; build standalone, pacote Debian, Flatpak e release por tag; tray icon do binário com menu de ações em sessões gráficas desktop

**Out of scope:** contas multiusuário e papéis distintos; verificação de host key SSH no comportamento atual; protocolo FTP; X11 forwarding; sincronização em nuvem ou backend multi-dispositivo; upload local no mini painel lateral; arrastar e soltar para escolher split view; varredura de malware ou validação semântica de arquivos; API pública versionada ou documentação OpenAPI; tradução completa de todos os modais e ferramentas internas; tipos de sessão Telnet, RDP, VNC, FTP, Mosh e Browser declarados no modelo, mas sem implementação real; autenticação SSH via ssh-agent; responsividade mobile e conformidade formal WCAG; recuperação self-service da senha do painel; MFA ou tokens de API separados; backup ou retenção automática de dados locais; ícone de tray dinâmico de estado e notificações desktop; autostart-on-login gerenciado pelo tray; minimize-to-tray de janela nativa

## acesso (AUT) - Autenticação e autorização do painel web.
- **CredencialPainel**: origem, hash, salt, iteracoes, caminho, modo
- **TokenPainel**: valor, expira_em, assinatura
- **TentativaLogin**: ip, instante
- States CredencialPainel: ausente -> configurada -> ativa | desabilitada
- States TokenPainel: emitido -> valido -> expirado | invalidado
- `AUT-R01` Toda rota /api/* e /socket.io/* exige token válido, exceto status/login/setup e assets GET/HEAD.
- `AUT-R02` Sem credencial, APIs/sockets fora de status/login/setup retornam 401 e o primeiro setup vence.
- `AUT-R03` Setup inicial exige senha com pelo menos 4 caracteres e responde 409 se credencial já existe.
- `AUT-R04` Senha local usa PBKDF2-SHA256 com 210000 iterações, sal de 16 bytes e auth.json em modo 0600.
- `AUT-R05` VY_MASTER_PASSWORD tem precedência e usa SHA-256 da senha como segredo de comparação.
- `AUT-R06` Token é HMAC stateless com expiração de 24 h, aceito em Bearer ou ?token= para mídia/download.
- `AUT-R07` Trocar a senha altera o segredo HMAC e invalida tokens emitidos antes da troca.
- `AUT-R08` Login errado registra falha, aguarda 400 ms e retorna 401.
- `AUT-R09` Dez falhas em cinco minutos por IP fazem login responder 429 antes de verificar senha.
- `AUT-R10` VY_AUTH_DISABLED truthy ou DIST_DIR desativa o gate, exceto quando VY_MASTER_PASSWORD existe.
- `AUT-R11` /api/auth/change exige senha atual correta e é proibido quando credencial veio de ambiente.
- `AUT-R12` O parâmetro token é removido da URL antes de escrever o access log HTTP.
- `AUT-R13` Não há endpoint nem ação de logout; cliente descarta token ao expirar ou receber 401.
- `AUT-R14` Renovação de token exige novo login; não há refresh token separado.
- `AUT-R15` Autenticação usa token Bearer em localStorage, sem cookies nem sessão server-side.

**Stories:**
- `AUT-UC01` [P1] Operador configura a senha no primeiro acesso (AUT-R02, AUT-R03, AUT-R04, AUT-R06)
  - Given no configured credential, when the operator submits a password with at least 4 characters, then the PBKDF2 credential is stored and a token is returned
  - Given an existing credential, when setup is submitted again, then the API responds 409
- `AUT-UC02` [P1] Operador entra e usa API e sockets autenticados (AUT-R01, AUT-R05, AUT-R06, AUT-R08, AUT-R09, AUT-R10, AUT-R12, AUT-R13, AUT-R14, AUT-R15)
  - Given a configured credential, when the operator logs in with the correct password, then a stateless token valid for 24 hours is issued
  - Given ten failed logins from one IP in five minutes, when another login is attempted, then the API responds 429 before checking the password
  - Given an expired token, when the client calls an authenticated API, then the response is 401 and the client returns to the lock screen
- `AUT-UC03` [P2] Operador troca a senha do painel (AUT-R07, AUT-R11)
  - Given a valid token, when the operator sends the correct current password and a valid new password, then previous tokens are invalidated and a fresh token is returned
  - Given a credential from VY_MASTER_PASSWORD, when password change is attempted, then the API rejects it

## sessoes (SES) - Conexões SSH, shell local, túneis e retomada de terminal.
- **SessaoTerminal**: resumeId, host, user, cols, rows, scrollback, estado
- **TunelSSH**: type, localPort, remoteHost, remotePort
- **HopSSH**: sessionId, host, port, user, credencial
- States SessaoTerminal: conectando -> conectada | morta; conectada -> estacionada -> retomada | encerrada
- States TunelSSH: inativo -> escutando -> encerrado | erro
- `SES-R01` SSH usa senha e/ou chave privada; sem credencial a conexão falha antes do dial.
- `SES-R02` Porta padrão SSH é 22 e usuário padrão é root quando omitidos.
- `SES-R03` Host keys SSH não são verificadas; backend atual usa InsecureIgnoreHostKey.
- `SES-R04` Dial SSH tem timeout de 20 s e hops usam canal direct-tcpip sequencial.
- `SES-R05` Falha em qualquer hop emite ssh-error com índice do hop e marca a sessão como morta.
- `SES-R06` Keepalive OpenSSH roda a cada 30 s em todos os hops; falha emite ssh-close.
- `SES-R07` Terminal remoto usa PTY xterm-256color, padrão 80x24, com stderr unido ao stdout.
- `SES-R08` Shell local usa PTY Unix ou ConPTY Windows e inicia no home quando cwd é vazio.
- `SES-R09` resumeId estável retoma sessão estacionada sem nova autenticação; ssh-connect duplicado no socket é ignorado.
- `SES-R10` Sessão estacionada após disconnect expira e é destruída em 60 segundos.
- `SES-R11` Scrollback é limitado a 128 KiB e resume envia somente o delta após offset seen.
- `SES-R12` Sessão morta não é retomada; connect posterior com mesmo resumeId cria sessão nova.
- `SES-R13` Túneis -L e -D escutam somente em 127.0.0.1; -R usa o bind remoto informado.
- `SES-R14` SOCKS5 dinâmico aceita CONNECT sem autenticação para IPv4, domínio e IPv6.
- `SES-R15` Destruir sessão fecha PTY/SSH/SFTP/túneis/hops/log; logs clean/raw usam 0600 em ~/.vy-termweb/logs.

**Stories:**
- `SES-UC01` [P1] Operador abre um terminal SSH (SES-R01, SES-R02, SES-R03, SES-R04, SES-R05, SES-R06, SES-R07)
  - Given valid SSH credentials, when the operator connects, then the backend dials with a 20 second timeout and opens an xterm-256color PTY
  - Given a failing intermediate hop, when the chain is dialed, then ssh-error identifies the hop and the session is marked dead
- `SES-UC02` [P1] Cliente retoma uma sessão depois de queda de transporte (SES-R09, SES-R10, SES-R11, SES-R12, SES-R15)
  - Given a parked live session, when the client reconnects with the same resumeId within 60 seconds, then only the missing scrollback delta is replayed
  - Given a dead or expired session, when the same resumeId connects again, then a new session is created instead of resuming
- `SES-UC04` [P1] Operador abre um shell local (SES-R08)
  - Given an empty cwd, when the operator opens a local shell, then it starts in the user home through a Unix PTY or Windows ConPTY
- `SES-UC03` [P2] Operador abre um túnel dinâmico SOCKS5 (SES-R13, SES-R14)
  - Given a connected SSH session with a dynamic tunnel, when a SOCKS5 CONNECT arrives, then it is proxied through SSH without local authentication
  - Given a local or dynamic tunnel, when its listener starts, then it binds only to 127.0.0.1

## configuracao (CFG) - Persistência local, vault, sessões, grupos, macros, importação e exportação.
- **Vault**: kdf, iteracoes, salt, verify, hint, estado
- **Session**: id, name, type, host, port, user, password, groupId, jumpChain, logging
- **SSHKey**: id, name, content, type, createdAt
- **Macro**: id, name, shortcut, commands, createdAt
- **SessionGroup**: id, name, color, defaults
- States Vault: inexistente -> bloqueado -> desbloqueado | redefinido
- States Macro: rascunho -> salvo -> executado | excluido
- `CFG-R01` Sessões, chaves, macros, grupos, tema, fonte, idioma e token usam localStorage vy-termweb:* sem sincronização entre abas; a última escrita sobrescreve o valor inteiro.
- `CFG-R02` Vault deriva chave AES-GCM-256 por PBKDF2-SHA256 com 310000 iterações.
- `CFG-R03` Campo secreto criptografado usa prefixo enc:v1: e pode coexistir com plaintext legado.
- `CFG-R04` Chave mestra do vault existe só em memória; bloquear a descarta sem apagar credenciais.
- `CFG-R05` Reset do vault apaga metadados e a UI remove campos enc: de sessões e chaves.
- `CFG-R06` Após setup/unlock, senhas e chaves plaintext existentes são migradas para enc:v1:.
- `CFG-R07` Valores da sessão prevalecem sobre defaults do grupo; grupo só preenche campo vazio.
- `CFG-R08` Jump chain usa no máximo 5 sessões e para ao encontrar sessão ausente ou ciclo.
- `CFG-R09` Macro executa passos em ordem; delay inválido vira 1000 ms.
- `CFG-R10` Escapes \n, \r, \t, \b, \e, \xNN, \uNNNN e \\ em macros viram bytes antes do envio.
- `CFG-R11` Env exports e macro startup rodam uma vez após ready inicial, nunca em resume.
- `CFG-R12` Só nomes POSIX válidos viram exports; valores são citados com aspas simples.
- `CFG-R13` Exportação remove conteúdo das chaves privadas, mas inclui sessões com campos de senha armazenados.
- `CFG-R14` Importação aceita array/sessions; sem id/name ou id existente ignora; duplicados internos passam; JSON inválido alerta.
- `CFG-R15` Migração copia termweb:* para vy-termweb:* sem sobrescrever valores existentes.

**Stories:**
- `CFG-UC05` [P1] Operador mantém configurações e migra dados legados no navegador (CFG-R01, CFG-R15)
  - Given saved sessions and preferences, when the browser reloads, then vy-termweb localStorage values are read again
  - Given legacy termweb keys and existing vy-termweb keys, when migration runs, then legacy values are copied without overwriting existing values
- `CFG-UC01` [P2] Operador ativa o vault e salva credenciais (CFG-R02, CFG-R03, CFG-R04, CFG-R05, CFG-R06)
  - Given no vault, when the operator sets a master password, then secrets are encrypted with AES-GCM using a PBKDF2 key of 310000 iterations
  - Given plaintext secrets and an unlocked vault, when unlock or setup finishes, then those secrets are migrated to enc:v1:
  - Given a lost vault password, when the operator resets the vault, then metadata and encrypted secret fields are removed while sessions remain
- `CFG-UC02` [P2] Operador usa defaults de grupo e jump chain (CFG-R07, CFG-R08)
  - Given a session with an empty user and a group default user, when the payload is built, then the group value fills the empty field
  - Given a jump chain with a cycle, when the payload is built, then expansion stops before repeating a session
- `CFG-UC04` [P2] Operador exporta e importa sessões (CFG-R13, CFG-R14)
  - Given saved sessions and keys, when exporting, then private key contents are omitted and stored session password fields remain in the JSON
  - Given an import file with invalid entries or existing ids, when importing, then those entries are ignored and invalid JSON shows an alert
- `CFG-UC03` [P3] Operador cria e executa macro de startup (CFG-R09, CFG-R10, CFG-R11, CFG-R12)
  - Given a startup macro with commands and delays, when the first terminal ready event happens, then commands run in order once
  - Given the same session is resumed, when ssh-resumed arrives, then env exports and startup macro are not run again

## arquivos (ARQ) - Gerenciador e editor de arquivos locais, thumbnails e operações de filesystem.
- **EntradaLocal**: path, name, type, size, mtime, owner, permissions
- **DocumentoEditor**: path, content, mode, origem, estado
- **Thumbnail**: path, size, cacheKey, estado
- States DocumentoEditor: fechado -> aberto -> modificado -> salvo | erro
- States Thumbnail: ausente -> gerando -> cacheada | falha
- `ARQ-R01` /api/local-fs sem path lista home e retorna diretórios antes de arquivos, ordenados por nome.
- `ARQ-R02` APIs locais resolvem caminhos com filepath.Abs e aceitam qualquer alvo dentro dos privilégios do processo.
- `ARQ-R03` /api/local-file só serve arquivo regular e usa attachment quando download=1.
- `ARQ-R04` Nomes novos de mkdir/rename/upload removem barras e espaços nas pontas; vazio retorna 400 e oldName não é sanitizado.
- `ARQ-R05` Excluir / ou home é recusado; demais exclusões usam remoção recursiva.
- `ARQ-R06` local-write grava texto 0644; local-upload exige base64 válido e grava bytes 0644.
- `ARQ-R07` File Manager filtra substring case-insensitive em nome/tipo e ordena colunas details sem paginar.
- `ARQ-R08` Cópia rejeita lista vazia/destino inválido; cria " - Copy"/" - Copy (n)" sem sobrescrever e erro deixa parciais.
- `ARQ-R09` Copiar ou mover pasta para dentro de si mesma retorna erro 400.
- `ARQ-R10` Movimentação rejeita lista vazia/destino inválido; destino existente retorna 409 e fontes anteriores permanecem movidas.
- `ARQ-R11` Payload JSON das APIs locais é limitado a 60 MiB pelo backend.
- `ARQ-R12` Thumbnails aceitam extensões imagem/vídeo/HEIC conhecidas; demais retornam 415.
- `ARQ-R13` Thumbnail limita tamanho entre 32 e 1024 px e cacheia JPEG por sha1 path/mtime/size em os.TempDir()/vy-termweb-thumbs.
- `ARQ-R14` ffmpeg gera thumbnails com até 4 processos concorrentes e timeout de 20 s.
- `ARQ-R15` Editor rejeita arquivo cujo texto contenha NUL como binário não editável.

**Stories:**
- `ARQ-UC01` [P1] Operador navega e abre arquivo local (ARQ-R01, ARQ-R02, ARQ-R03, ARQ-R15)
  - Given a readable directory, when it is listed, then directories come before files and names are sorted case-insensitively
  - Given a file containing NUL bytes, when it is opened in the editor, then it is rejected as binary
- `ARQ-UC02` [P2] Operador copia, move ou exclui uma seleção local (ARQ-R05, ARQ-R08, ARQ-R09, ARQ-R10)
  - Given a destination name collision, when files are copied, then a " - Copy" variant is created without overwriting
  - Given a move whose destination already exists, when the operation runs, then it returns 409 and later sources are not processed
  - Given the target is root or home, when delete is requested, then the backend refuses the recursive removal
- `ARQ-UC03` [P2] Operador envia ou grava arquivo local (ARQ-R04, ARQ-R06, ARQ-R11)
  - Given a valid base64 upload, when it is sent, then the bytes are written with mode 0644
  - Given invalid base64 or an empty cleaned name, when upload is sent, then the API responds 400
- `ARQ-UC05` [P2] Operador filtra e ordena uma pasta (ARQ-R01, ARQ-R07)
  - Given a directory listing, when the operator types a filter, then names and type labels are matched case-insensitively without pagination
- `ARQ-UC04` [P3] Operador vê thumbnails de mídia local (ARQ-R12, ARQ-R13, ARQ-R14)
  - Given a supported image or video, when a thumbnail is requested twice without changes, then the second response uses the sha1 cache
  - Given many thumbnail requests, when ffmpeg runs, then at most four processes run concurrently and each times out after 20 seconds

## sftp (SFT) - Operações de arquivos remotos e edição via SFTP.
- **SessaoSFTP**: sessionId, client, estado
- **EntradaRemota**: path, name, type, size, mtime
- **ArquivoRemoto**: path, content, size
- States SessaoSFTP: pendente -> pronta | falhou -> retomada
- States ArquivoRemoto: fechado -> aberto -> modificado -> salvo | erro
- `SFT-R01` SFTP inicia após SSH e emite sftp-ready ou sftp-error sem bloquear o terminal.
- `SFT-R02` Falha de init SFTP é retentada ao retomar sessão se não houver init pendente.
- `SFT-R03` sftp-ls sem path usa . e resolve o alvo via RealPath quando possível.
- `SFT-R04` Download lê o arquivo remoto inteiro em memória antes de emitir sftp-file-content.
- `SFT-R05` Upload sobrescreve o destino sem checar colisão; upload e escrita decodificam bytes/base64 e string inválida vira texto bruto.
- `SFT-R06` sftp-write rejeita path vazio e trunca ou cria arquivo remoto via Create.
- `SFT-R07` sftp-read recusa arquivo maior que 8 MiB quando stat informa tamanho.
- `SFT-R08` Delete usa RemoveDirectory para type dir, que falha se não estiver vazio, e Remove para demais tipos.
- `SFT-R09` mkdir e rename executam sem validação de colisão ou confirmação no backend.
- `SFT-R10` Erros SFTP são emitidos como sftp-error com prefixo da operação.
- `SFT-R11` Edição remota usa socket dedicado por sessão com resumeId editor-<sessionId>.
- `SFT-R12` Frontend envia conteúdo remoto em base64 porque binário em payload map não chega ao Go.
- `SFT-R13` Leitura e escrita remota do editor têm timeout de 30 s no frontend.
- `SFT-R14` Editor remoto rejeita conteúdo decodificado que contenha NUL como binário.
- `SFT-R15` Upload emite sftp-upload-success; delete/write/mkdir/rename emitem sftp-action-success com campos da operação.

**Stories:**
- `SFT-UC01` [P1] Operador lista e baixa arquivo remoto (SFT-R01, SFT-R02, SFT-R03, SFT-R04)
  - Given an established SSH session, when SFTP initialization succeeds, then sftp-ready is emitted without blocking the terminal
  - Given a remote file, when download is requested, then the backend reads it fully into memory and emits sftp-file-content
- `SFT-UC02` [P1] Operador envia, renomeia ou apaga arquivo remoto (SFT-R05, SFT-R08, SFT-R09, SFT-R10, SFT-R15)
  - Given an existing remote file with the same upload name, when upload is sent, then the destination is overwritten without a collision check
  - Given a nonempty remote directory, when delete is requested, then RemoveDirectory fails and sftp-error is emitted
- `SFT-UC03` [P2] Operador edita arquivo remoto (SFT-R06, SFT-R07, SFT-R11, SFT-R12, SFT-R13, SFT-R14)
  - Given a remote text file under 8 MiB, when it is opened in the editor, then a dedicated editor socket reads it within 30 seconds
  - Given content containing NUL after base64 decoding, when it is opened, then the editor rejects it as binary

## rede (NET) - Scanner de rede local e ferramentas ping, portscan, traceroute e DNS.
- **HostRede**: ip, hostname, mac, vendor, latency, openPorts, deviceType
- **ScanRede**: subnets, gateway, estado
- **ConsultaDNS**: query, type, answers, error
- States ScanRede: inativo -> varrendo -> concluido | erro
- States ConsultaDNS: pendente -> respondida | erro
- `NET-R01` Scan usa subnets IPv4 /24 únicas de interfaces não-loopback, testa hosts 1 a 254 e limita probes a 64 concorrentes.
- `NET-R02` Scan emite scan-start com subnets/gateway, scan-result por host e scan-done ao final.
- `NET-R03` Probe rápido testa 13 portas TCP com timeout 600 ms e usa ping como fallback.
- `NET-R04` Host sem porta aberta e sem resposta ping é omitido dos resultados.
- `NET-R05` Hostname vem do primeiro PTR reverso sem ponto final; self usa hostname do sistema se vazio.
- `NET-R06` MAC usa ip neigh no Linux com fallback arp -a; vendor usa prefixo OUI de 3 bytes.
- `NET-R07` Classificação deviceType é determinística: self, gateway, vendor/hostname e portas.
- `NET-R08` Ping executa 4 probes, emite resultado por seq e resumo sent/received/min/avg/max.
- `NET-R09` Ping/traceroute aceitam host apenas com letras, dígitos, ponto, hífen, underline e dois-pontos.
- `NET-R10` Portscan aceita só IPv4 textual e limita a 256 portas válidas por execução.
- `NET-R11` Portscan sem lista usa deepScanPorts e cada probe TCP tem timeout de 800 ms.
- `NET-R12` Traceroute usa no máximo 15 hops e emite erro quando comando não está disponível.
- `NET-R13` DNS query vazia ou maior que 255 caracteres é ignorada sem resposta.
- `NET-R14` DNS de IPv4 faz PTR; demais consultas fazem A/AAAA via resolver do sistema.
- `NET-R15` Ação SSH/SFTP a partir do scan reutiliza sessão salva com mesmo host/porta/tipo; senão preenche modal.

**Stories:**
- `NET-UC01` [P2] Operador escaneia a LAN (NET-R01, NET-R02, NET-R03, NET-R04)
  - Given non-loopback IPv4 interfaces, when a scan starts, then hosts 1 to 254 of each unique /24 prefix are probed with at most 64 concurrent probes
  - Given a host with no open scanned port and no ping response, when probes finish, then that host is omitted from results
- `NET-UC03` [P2] Operador diagnostica um host (NET-R08, NET-R09, NET-R10, NET-R11, NET-R12, NET-R13, NET-R14)
  - Given a valid host, when ping runs, then four probe results and a summary are emitted
  - Given more than 256 requested ports, when portscan runs, then only the first 256 valid ports are probed
  - Given an oversized DNS query, when net-dns is sent, then it is ignored without a response
- `NET-UC04` [P2] Operador abre SSH ou SFTP a partir de porta descoberta (NET-R15)
  - Given a saved session with the same host, port and type, when the operator chooses SSH or SFTP from the scan, then that session is reused; otherwise the modal is prefilled
- `NET-UC02` [P3] Operador identifica um dispositivo encontrado (NET-R05, NET-R06, NET-R07)
  - Given a responding host, when scan-result is emitted, then hostname, MAC vendor and deterministic deviceType are included when available

## sistema (SYS) - Status do servidor, informações de hardware e integração com o host/Flatpak.
- **StatusServidor**: version, bootId, uptime, platform, hostname, memory
- **InfoSistema**: cpu, memory, board, gpus, storage, os
- **ComandoHost**: nome, args, ambiente
- `SYS-R01` /api/system/status retorna version, bootId, uptime, runtime Go, memória, platform e hostname.
- `SYS-R02` /api/system/info coleta dados conforme Linux, Windows ou macOS e retorna JSON único.
- `SYS-R03` Fallback garante CPU name como arquitetura e threads como NumCPU quando coleta falha.
- `SYS-R04` Linux usa lscpu, /proc, dmidecode, lspci, sysfs, nvidia-smi e df quando disponíveis.
- `SYS-R05` Memória informa total e, quando disponíveis, disponível, swap e slots SPD.
- `SYS-R06` Falha em comando opcional não derruba coleta; campos ficam ausentes ou vazios.
- `SYS-R07` Storage reporta device, mount, fs, sizeBytes e usedBytes, excluindo pseudo-filesystems.
- `SYS-R08` Dentro de Flatpak, hostCommand usa flatpak-spawn --host; fora dele executa direto.
- `SYS-R09` Local shell Flatpak passa --directory quando cwd existe e usa shell -l do host.
- `SYS-R10` Dentro de Flatpak, leituras sysfs podem refletir visão filtrada do sandbox.
- `SYS-R11` Servidor abre navegador automaticamente quando NO_OPEN não é 1.
- `SYS-R12` Cada boot gera bootId emitido em server-boot para invalidar caches do cliente.

**Stories:**
- `SYS-UC01` [P2] Operador vê status do servidor no rodapé (SYS-R01, SYS-R12)
  - Given the server is running, when the footer refreshes, then version, bootId, uptime, platform, hostname and memory are available
- `SYS-UC02` [P2] Operador abre System Info (SYS-R02, SYS-R03, SYS-R04, SYS-R05, SYS-R06, SYS-R07)
  - Given optional hardware commands are unavailable, when system info is collected, then collection still returns JSON with missing or empty fields
- `SYS-UC03` [P3] Operador usa shell do host dentro de Flatpak (SYS-R08, SYS-R09, SYS-R10, SYS-R11)
  - Given the app runs inside Flatpak, when a host command or shell is needed, then it is executed through flatpak-spawn --host

## interface (UI) - Shell visual, abas, rotas, i18n, clipboard, split e ferramentas auxiliares.
- **Aba**: id, type, title, sessionId, status
- **Rota**: path, tabType, sessionId
- **Idioma**: lang, dicionario, persistencia
- **LayoutSplit**: mode, splitTabId
- States Aba: existente -> ativa -> inativa | fechada
- States LayoutSplit: none -> vertical | horizontal -> none
- `UI-R01` Rotas /, /files, /editor, /calc, /netscan, /sysinfo, /session/:id e /sftp/:id abrem abas.
- `UI-R02` Back/forward do navegador usa pushState/popstate sem dependência de router.
- `UI-R03` Aba home não pode ser fechada.
- `UI-R04` Abrir mesma sessão e tipo reutiliza aba; abas SSH e SFTP da mesma sessão coexistem.
- `UI-R05` Exclusões de arquivo/sessão/vault pedem confirmação; macros e grupos são excluídos sem confirmação.
- `UI-R06` Clique duplo/race ao abrir sessão é bloqueado por guarda temporária.
- `UI-R07` Histórico mantém as 10 sessões abertas mais recentes, sem duplicar id.
- `UI-R08` Ações Files criam nova aba; deep-link ou evento reutiliza a aba Files mais antiga.
- `UI-R09` Idiomas en/pt-BR/es usam navigator ou escolha salva; fallback é inglês e depois a chave.
- `UI-R10` Erros aparecem contextualmente; nem toda tela implementa loading, vazio, erro e sucesso uniformes.
- `UI-R11` Mudança de bootId limpa sessionStorage e recarrega uma vez para invalidar caches.
- `UI-R12` Split vertical/horizontal mostra outra aba e fechar split zera mode e splitTabId.
- `UI-R13` Multi-exec e paste enviam input aos terminais; copy/cut copiam a seleção ativa e falhas de clipboard são silenciosas.
- `UI-R14` 401 com token limpa credencial local, dispara auth-expired e retorna o painel à LockScreen.
- `UI-R15` Rota desconhecida não tem página 404 dedicada; applyRoute mantém a aba atual ou home.

**Stories:**
- `UI-UC01` [P1] Operador abre um deep-link (UI-R01, UI-R02, UI-R08, UI-R15)
  - Given a deep link to /files, when the app loads, then the canonical or oldest Files tab is activated
  - Given an unknown route, when the route is applied, then no dedicated 404 page appears and the current tab or home remains
- `UI-UC02` [P1] Operador navega entre abas e evita duplicação (UI-R03, UI-R04, UI-R05, UI-R06, UI-R07)
  - Given an open SSH tab for a session, when the same session and type are opened again, then the existing tab is activated instead of duplicated
  - Given the home tab, when the operator tries to close it, then it remains open
- `UI-UC05` [P1] Token expira durante o uso (UI-R10, UI-R11, UI-R14)
  - Given an authenticated request receives 401, when the client had a token, then the token is cleared, auth-expired fires and LockScreen returns
  - Given the server bootId changes, when status is refreshed, then sessionStorage is cleared and the app reloads once
- `UI-UC03` [P2] Operador troca idioma (UI-R09)
  - Given a saved language choice, when the app starts, then that dictionary is used; missing keys fall back to English and then to the key
- `UI-UC04` [P2] Operador copia, cola e usa split view (UI-R12, UI-R13)
  - Given another tab selected in the split pane, when split mode is enabled, then that tab renders beside or below the main tab
  - Given clipboard permission is denied, when copy or paste fails, then the failure is silent

## distribuicao (DIST) - Builds, pacotes Debian/Flatpak, serviço systemd, desenvolvimento e release.
- **BuildAlvo**: goos, goarch, binary, sha256
- **PacoteDeb**: arch, version, revision, service, defaults
- **Flatpak**: appId, runtime, finishArgs, bundle
- **Release**: tag, assets, estado
- States Release: commit -> tag -> build -> publicada | falha
- States PacoteDeb: buildado -> instalado -> habilitado | removido
- `DIST-R01` build-go.sh compila os alvos com SHA256SUMS; Linux/Windows usam CGO_ENABLED=0 e darwin usa CGO em runner macOS por causa do tray.
- `DIST-R02` Build sincroniza frontend/dist para backend/dist porque backend usa go:embed all:dist.
- `DIST-R03` build-deb.sh suporta amd64/arm64 e extrai versão de appVersion em backend/main.go.
- `DIST-R04` Pacote .deb instala binário, launcher, systemd unit e /etc/default/vy-termweb.
- `DIST-R05` Serviço inicia como root e launcher dropa para RUN_AS_USER via setpriv --init-groups.
- `DIST-R06` postinst preenche RUN_AS_USER com SUDO_USER ou uid 1000, chmod 600 e habilita serviço.
- `DIST-R07` /etc/default/vy-termweb pode conter senha plaintext e deve permanecer legível só por root.
- `DIST-R08` Flatpak usa app-id io.github.yotserlab.vytermweb e runtime org.freedesktop.Platform 25.08.
- `DIST-R09` Flatpak finish-args incluem network, filesystem host, org.freedesktop.Flatpak e socket session-bus para o StatusNotifierItem.
- `DIST-R10` Build Flatpak fonte usa extensões node20/golang e build-args --share=network.
- `DIST-R11` Release em tag v* compila binários/debs e reempacota linux-amd64 como Flatpak.
- `DIST-R12` Manifest repack instala binário pré-compilado sem compilar dentro do sandbox.
- `DIST-R13` build-flatpak.sh usa flatpak-builder ou fallback flatpak run org.flatpak.Builder.
- `DIST-R14` dev.sh roda backend em 32230 e Vite em 32231 com HMR dedicado em 32239.
- `DIST-R15` Release publica binários, SHA256SUMS, pacotes .deb e bundle Flatpak quando jobs passam.

**Stories:**
- `DIST-UC01` [P2] Operador gera binários multiplataforma (DIST-R01, DIST-R02)
  - Given a frontend production build, when build-go.sh runs, then backend/dist is synchronized and six CGO-disabled binaries plus SHA256SUMS are produced
- `DIST-UC05` [P2] Operador roda o ambiente de desenvolvimento com backend e HMR (DIST-R14)
  - Given the repository dependencies are installed, when dev.sh runs, then the backend uses port 32230, Vite uses 32231 and HMR uses 32239
- `DIST-UC02` [P3] Operador instala o serviço Debian (DIST-R03, DIST-R04, DIST-R05, DIST-R06, DIST-R07)
  - Given a built deb, when it is installed, then the binary, launcher, systemd unit and protected /etc/default/vy-termweb are installed
  - Given postinst runs with SUDO_USER or uid 1000 available, when installation completes, then RUN_AS_USER is written and the service is enabled
- `DIST-UC03` [P3] Operador gera o Flatpak (DIST-R08, DIST-R09, DIST-R10, DIST-R12, DIST-R13)
  - Given flatpak-builder or the fallback builder is available, when build-flatpak.sh runs, then a bundle using the documented host permissions is produced
- `DIST-UC04` [P3] Operador publica uma release por tag (DIST-R11, DIST-R15)
  - Given a v* tag and successful build jobs, when the release workflow finishes, then binaries, checksums, debs and the Flatpak bundle are published

## tray (TRA) - Ícone de bandeja do binário com menu de ações em sessões gráficas desktop.
- **TrayIcon**: estado, tooltip, icone
- **MenuItem**: id, label, acao, habilitado
- States TrayIcon: ausente -> ativo -> encerrado | erro
- States MenuItem: habilitado -> acionado | desabilitado
- `TRA-R01` Binário exibe tray icon apenas em sessão gráfica interativa: Linux exige DISPLAY ou WAYLAND_DISPLAY e session bus; Windows/macOS exigem processo interativo.
- `TRA-R02` Headless ou serviço systemd: binário nem tenta tray e comportamento permanece idêntico ao atual.
- `TRA-R03` Menu do tray contém exatamente Abrir painel, Copiar URL com token, Abrir pasta de logs e Sair, nessa ordem.
- `TRA-R04` Abrir painel usa o mesmo mecanismo de openBrowser por plataforma, incluindo flatpak-spawn --host.
- `TRA-R05` Copiar URL com token copia http://localhost:PORT?token=<token> com token mintado pelo próprio servidor; sem auth copia a URL limpa.
- `TRA-R06` Clipboard usa ferramenta do ambiente: wl-copy/xclip/xsel no Linux, pbcopy no macOS e API Win32 no Windows; sem ferramenta o item fica desabilitado.
- `TRA-R07` Abrir pasta de logs abre ~/.vy-termweb/logs no gerenciador de arquivos padrão da plataforma.
- `TRA-R08` Sair encerra o processo gracefulmente, destruindo sessões PTY/SSH antes do exit.
- `TRA-R09` Linux implementa StatusNotifierItem sobre D-Bus em Go puro com ícone PNG embutido, sem CGO.
- `TRA-R10` Windows usa Shell_NotifyIcon via x/sys/windows sem CGO; macOS usa NSStatusItem via CGO/objc.

**Stories:**
- `TRA-UC01` [P1] Operador abre o painel pelo tray (TRA-R01, TRA-R03, TRA-R04)
  - Given a graphical session with the server running, when the operator clicks Abrir painel, then the panel URL opens in the default browser
- `TRA-UC02` [P1] Operador copia a URL autenticada pelo tray (TRA-R05, TRA-R06)
  - Given auth is enabled, when the operator clicks Copiar URL com token, then the clipboard receives the URL with a freshly minted token
  - Given no clipboard tool is available, when the menu is built, then the copy item is disabled
- `TRA-UC04` [P1] Operador encerra o servidor pelo tray (TRA-R08)
  - Given active PTY or SSH sessions, when the operator clicks Sair, then sessions are destroyed before the process exits
- `TRA-UC05` [P1] Binário headless roda sem tray (TRA-R02)
  - Given no DISPLAY/WAYLAND_DISPLAY or a systemd service context, when the binary starts, then no tray is attempted and behavior is unchanged
- `TRA-UC03` [P2] Operador abre a pasta de logs pelo tray (TRA-R07)
  - Given the server is running, when the operator clicks Abrir pasta de logs, then ~/.vy-termweb/logs opens in the platform file manager
- `TRA-UC06` [P2] Binário exibe tray nas três plataformas desktop (TRA-R09, TRA-R10)
  - Given a Linux desktop with a StatusNotifierWatcher, when the binary starts, then the icon registers over D-Bus without CGO
  - Given macOS, when the binary starts, then the icon appears via NSStatusItem in the CGO-enabled darwin build

## Non-functional
- `NF01` Backend serve API, socket e SPA embutida em um único binário Go sem serviço externo obrigatório.
- `NF02` Listener HTTP usa 0.0.0.0 e porta PORT ou 32230 por padrão.
- `NF03` Socket.IO usa ping interval 10 s, ping timeout 30 s e payload HTTP máximo de 50 MiB.
- `NF04` Cliente socket tenta websocket primeiro e pode cair para polling.
- `NF05` Dependências Node e Go ficam fixadas em pnpm-lock.yaml e backend/go.sum.
- `NF06` Build alvo cobre Linux, macOS e Windows em amd64 e arm64.
- `NF07` Painel é single-user; operador autenticado recebe os privilégios do usuário do processo.
- `NF08` Respostas API JSON usam Cache-Control no-store; arquivos e thumbnails usam no-cache.
- `NF09` Verificação mínima usa lint, build frontend, go vet, go build e smoke tests socket relevantes.
- `NF10` Erros HTTP de API usam JSON com campo error e status 400/401/404/409/415/429/500 conforme rota.
- `NF11` Somente login tem rate limit próprio; esse limite não emite cabeçalhos informativos.
- `NF12` Logs operacionais são texto simples sem request id, métricas estruturadas ou tracing.
- `NF13` UI React renderiza texto como dado; backend não usa SQL nem interpola comandos de diagnóstico em shell.
- `NF14` Listagens locais e scans não paginam; limites de concorrência existem em scan e thumbnails.
- `NF15` IDs de sessões/macros/abas são strings locais baseadas em timestamp, sem significado de segurança.
- `NF16` Mudanças de dependência devem ser auditadas com osv-scanner e lockfiles atualizados consistentemente.

## Assumptions (assumed, not confirmed)
- `A01` Spec retroativa descreve comportamento observado em código, git, HANDOFF e LOGWORK em 2026-12-07.
- `A02` Operador aceita o risco de um painel administrativo com acesso amplo ao host.
- `A03` Host key SSH sem verificação é comportamento legado conhecido, não endosso de segurança.
- `A04` Detecção de sessão gráfica por env vars/session bus pode falhar; nesse caso o binário degrada para no-op seguro sem tray.
- `A05` Token no clipboard é exposição transitória aceita porque a cópia é ação explícita do operador.

## Technical plan
- **backend**: Go 1.27.1, net/http, socket.io v2, golang.org/x/crypto/ssh, pkg/sftp, creack/pty e conpty
- **frontend**: React 19, TypeScript, Vite 6, Tailwind 4, xterm.js, Monaco Editor e socket.io-client
- **storage**: localStorage do navegador, arquivos em ~/.vy-termweb e estado de sessões em memória no backend
- **packaging**: scripts shell, binários Go CGO_ENABLED=0, pacote Debian/systemd, Flatpak e GitHub Actions
- **tests**: tsc --noEmit, vite build, go vet/build e smoke tests socket em tests/*.mjs
- `D01` Backend em Go porque um binário único embute a SPA e simplifica instalação local.
- `D02` React 19 + Vite + TypeScript porque a SPA usa HMR em desenvolvimento e build estático embutido.
- `D03` Socket.IO porque terminal, SFTP e scan exigem eventos bidirecionais com fallback de transporte.
- `D04` xterm.js com PTY Unix/ConPTY porque o produto central é terminal interativo real.
- `D05` Credenciais de painel em PBKDF2/HMAC stateless porque não há banco nem multiusuário.
- `D06` Configurações em localStorage porque o app é single-user local e não sincroniza entre dispositivos.
- `D07` golang.org/x/crypto/ssh e pkg/sftp porque SSH/SFTP são protocolos centrais implementados no backend.
- `D08` Acesso amplo ao filesystem/host é deliberado para ferramenta sysadmin, limitado pelo gate de autenticação.
- `D09` ffmpeg do host e cache em tmpdir porque thumbnails usam codecs existentes sem embutir ffmpeg.
- `D10` systemd .deb inicia como root e dropa para usuário porque o painel deve operar com privilégios do usuário final.
- `D11` Flatpak usa flatpak-spawn --host porque uma ferramenta sysadmin precisa alcançar o host apesar do sandbox.
- `D12` API HTTP é interna da SPA e socket.io é o contrato principal, então OpenAPI público fica fora de escopo.
- `D13` Tray usa implementação nativa por plataforma em Go puro onde possível (D-Bus SNI no Linux, Win32 no Windows) porque o pipeline de release depende de binários estáticos CGO_ENABLED=0.
- `D14` macOS é a única exceção de CGO porque NSStatusItem exige Objective-C; builds darwin passam a compilar em runner macOS nativo em vez de cross-compile.

## Data model
- **CredencialPainel**: origem: string env|arquivo, hash: bytes derivados, salt: bytes base64, iteracoes: inteiro positivo, caminho: string absoluto, modo: string permissões 0600
- **TokenPainel**: valor: string base64url, expira_em: unix seconds, assinatura: HMAC-SHA256 base64url
- **TentativaLogin**: ip: string cliente, instante: timestamp
- **SessaoTerminal**: resumeId: string estável, host: string, user: string, cols: inteiro positivo, rows: inteiro positivo, scrollback: string até 128 KiB, estado: string enum
- **TunelSSH**: type: string local|remote|dynamic, localPort: inteiro porta, remoteHost: string, remotePort: inteiro porta
- **HopSSH**: sessionId: string referência local, host: string, port: inteiro porta, user: string, credencial: string ou chave
- **Vault**: kdf: string PBKDF2, iteracoes: inteiro 310000, salt: base64, verify: base64 AES-GCM, hint: string, estado: string enum
- **Session**: id: string local, name: string obrigatória, type: string enum, host: string opcional, port: inteiro opcional, user: string opcional, password: string plaintext ou enc:v1, groupId: string opcional, jumpChain: lista até 5 ids, logging: string off|clean|raw
- **SSHKey**: id: string local, name: string, content: string PEM ou enc:v1, type: string RSA|ED25519|ECDSA, createdAt: unix ms
- **Macro**: id: string local, name: string, shortcut: string opcional, commands: lista de passos, createdAt: unix ms
- **SessionGroup**: id: string local, name: string, color: string opcional, defaults: objeto parcial de Session
- **EntradaLocal**: path: string absoluto, name: string, type: string file|dir, size: inteiro bytes, mtime: unix seconds, owner: string, permissions: string modo
- **DocumentoEditor**: path: string, content: string texto, mode: string local|remoto, origem: string, estado: string enum
- **Thumbnail**: path: string absoluto, size: inteiro 32-1024, cacheKey: sha1 hex, estado: string enum
- **SessaoSFTP**: sessionId: string, client: referência em memória, estado: string enum
- **EntradaRemota**: path: string remoto, name: string, type: string file|dir, size: inteiro bytes, mtime: unix seconds
- **ArquivoRemoto**: path: string remoto, content: bytes ou base64, size: inteiro bytes
- **HostRede**: ip: string IPv4, hostname: string, mac: string, vendor: string, latency: inteiro ms, openPorts: lista inteiros, deviceType: string
- **ScanRede**: subnets: lista prefixos IPv4, gateway: string IPv4, estado: string enum
- **ConsultaDNS**: query: string até 255, type: string A|AAAA|PTR, answers: lista strings, error: string opcional
- **StatusServidor**: version: string, bootId: string único por processo, uptime: seconds float, platform: string GOOS, hostname: string, memory: objeto bytes
- **InfoSistema**: cpu: objeto, memory: objeto, board: objeto, gpus: lista objetos, storage: lista objetos, os: objeto
- **ComandoHost**: nome: string executável, args: lista strings, ambiente: string host|flatpak
- **Aba**: id: string local, type: string enum, title: string, sessionId: string opcional, status: string enum
- **Rota**: path: string, tabType: string enum, sessionId: string opcional
- **Idioma**: lang: string en|pt-BR|es, dicionario: objeto chave-valor, persistencia: string localStorage
- **LayoutSplit**: mode: string none|vertical|horizontal, splitTabId: string opcional
- **BuildAlvo**: goos: string, goarch: string, binary: string caminho, sha256: string hex
- **PacoteDeb**: arch: string amd64|arm64, version: string, revision: string, service: string unit, defaults: string caminho
- **Flatpak**: appId: string, runtime: string, finishArgs: lista strings, bundle: string caminho
- **Release**: tag: string v*, assets: lista caminhos, estado: string enum
- **TrayIcon**: estado: string enum, tooltip: string, icone: PNG embutido bytes
- **MenuItem**: id: string, label: string, acao: string enum, habilitado: boolean

## Contracts
- Contract `POST /api/auth/setup`: setup inicial -> AUT-R02, AUT-R03, AUT-R04, AUT-R06
- Contract `POST /api/auth/login`: login -> AUT-R06, AUT-R08, AUT-R09
- Contract `POST /api/auth/change`: troca senha -> AUT-R07, AUT-R11
- Contract `GET /api/system/status`: status -> SYS-R01, SYS-R12
- Contract `GET /api/system/info`: inventário sistema -> SYS-R02, SYS-R03, SYS-R04, SYS-R05, SYS-R06, SYS-R07
- Contract `GET /api/local-fs`: lista local -> ARQ-R01, ARQ-R02
- Contract `GET /api/local-file`: download/leitura local -> ARQ-R03
- Contract `POST /api/local-write`: grava texto -> ARQ-R06, ARQ-R11
- Contract `POST /api/local-upload`: upload base64 -> ARQ-R04, ARQ-R06, ARQ-R11
- Contract `POST /api/local-copy`: cópia local -> ARQ-R08, ARQ-R09
- Contract `POST /api/local-move`: movimentação local -> ARQ-R09, ARQ-R10
- Contract `DELETE /api/local-entry`: exclusão local -> ARQ-R05
- Contract `GET /api/local-thumb`: thumbnail -> ARQ-R12, ARQ-R13, ARQ-R14
- Contract `socket ssh-connect`: terminal SSH e retomada -> SES-R01, SES-R04, SES-R09, SES-R12
- Contract `socket local-shell`: shell local -> SES-R08
- Contract `socket ssh-input`: input terminal -> SES-R07, SES-R08
- Contract `socket disconnect`: estacionamento sessão -> SES-R10, SES-R15
- Contract `socket sftp-ls`: listagem remota -> SFT-R03, SFT-R10
- Contract `socket sftp-download`: download remoto -> SFT-R04
- Contract `socket sftp-upload`: upload remoto -> SFT-R05, SFT-R15
- Contract `socket sftp-rm`: delete remoto -> SFT-R08, SFT-R15
- Contract `socket sftp-read`: leitura editor remoto -> SFT-R07, SFT-R13
- Contract `socket sftp-write`: escrita editor remoto -> SFT-R06, SFT-R12, SFT-R14
- Contract `socket sftp-mkdir/rename`: mkdir rename -> SFT-R09, SFT-R15
- Contract `socket net-scan`: scan LAN -> NET-R01, NET-R02, NET-R03, NET-R04
- Contract `socket net-ping`: ping -> NET-R08, NET-R09
- Contract `socket net-portscan`: portscan -> NET-R10, NET-R11
- Contract `socket net-traceroute`: traceroute -> NET-R09, NET-R12
- Contract `socket net-dns`: DNS -> NET-R13, NET-R14
- Contract `screen /files`: file manager -> UI-R01, UI-R08, ARQ-R07
- Contract `screen /session/:id`: aba terminal -> UI-R01, UI-R04
- Contract `screen /sftp/:id`: aba SFTP -> UI-R01, UI-R04
- Contract `screen split/multiexec`: split clipboard multiexec -> UI-R12, UI-R13
- Contract `tray menu actions`: ações do menu de bandeja -> TRA-R03, TRA-R04, TRA-R05, TRA-R06, TRA-R07, TRA-R08

## Tasks (dependency order; MVP = P1)
- [x] `T01` Baseline técnica existente: backend Go, SPA React, Socket.IO, PTY, persistência local e decisões de plataforma (setup, -)
- [x] `T02` Operador configura a senha no primeiro acesso (AUT-UC01, P1) **MVP** after T01
- [x] `T03` Operador entra e usa API e sockets autenticados (AUT-UC02, P1) **MVP** after T01
- [x] `T04` Operador troca a senha do painel (AUT-UC03, P2) after T01
- [x] `T05` Operador abre um terminal SSH (SES-UC01, P1) **MVP** after T01
- [x] `T06` Cliente retoma uma sessão depois de queda de transporte (SES-UC02, P1) **MVP** after T01
- [x] `T07` Operador abre um túnel dinâmico SOCKS5 (SES-UC03, P2) after T01
- [x] `T08` Operador abre um shell local (SES-UC04, P1) **MVP** after T01
- [x] `T09` Operador ativa o vault e salva credenciais (CFG-UC01, P2) after T01
- [x] `T10` Operador usa defaults de grupo e jump chain (CFG-UC02, P2) after T01
- [x] `T11` Operador cria e executa macro de startup (CFG-UC03, P3) after T01
- [x] `T12` Operador exporta e importa sessões (CFG-UC04, P2) after T01
- [x] `T13` Operador mantém configurações e migra dados legados no navegador (CFG-UC05, P1) **MVP** after T01
- [x] `T14` Operador navega e abre arquivo local (ARQ-UC01, P1) **MVP** after T01
- [x] `T15` Operador copia, move ou exclui uma seleção local (ARQ-UC02, P2) after T01
- [x] `T16` Operador envia ou grava arquivo local (ARQ-UC03, P2) after T01
- [x] `T17` Operador vê thumbnails de mídia local (ARQ-UC04, P3) after T01
- [x] `T18` Operador filtra e ordena uma pasta (ARQ-UC05, P2) after T01
- [x] `T19` Operador lista e baixa arquivo remoto (SFT-UC01, P1) **MVP** after T01
- [x] `T20` Operador envia, renomeia ou apaga arquivo remoto (SFT-UC02, P1) **MVP** after T01
- [x] `T21` Operador edita arquivo remoto (SFT-UC03, P2) after T01
- [x] `T22` Operador escaneia a LAN (NET-UC01, P2) after T01
- [x] `T23` Operador identifica um dispositivo encontrado (NET-UC02, P3) after T01
- [x] `T24` Operador diagnostica um host (NET-UC03, P2) after T01
- [x] `T25` Operador abre SSH ou SFTP a partir de porta descoberta (NET-UC04, P2) after T01
- [x] `T26` Operador vê status do servidor no rodapé (SYS-UC01, P2) after T01
- [x] `T27` Operador abre System Info (SYS-UC02, P2) after T01
- [x] `T28` Operador usa shell do host dentro de Flatpak (SYS-UC03, P3) after T01
- [x] `T29` Operador abre um deep-link (UI-UC01, P1) **MVP** after T01
- [x] `T30` Operador navega entre abas e evita duplicação (UI-UC02, P1) **MVP** after T01
- [x] `T31` Operador troca idioma (UI-UC03, P2) after T01
- [x] `T32` Operador copia, cola e usa split view (UI-UC04, P2) after T01
- [x] `T33` Token expira durante o uso (UI-UC05, P1) **MVP** after T01
- [x] `T34` Operador gera binários multiplataforma (DIST-UC01, P2) after T01
- [x] `T35` Operador instala o serviço Debian (DIST-UC02, P3) after T01
- [x] `T36` Operador gera o Flatpak (DIST-UC03, P3) after T01
- [x] `T37` Operador publica uma release por tag (DIST-UC04, P3) after T01
- [x] `T38` Operador roda o ambiente de desenvolvimento com backend e HMR (DIST-UC05, P2) after T01
- [ ] `T39` Scaffolding do tray e detecção de sessão gráfica (TRA-UC05, P1) **MVP** after T01
- [ ] `T40` Menu do tray e ação Abrir painel (TRA-UC01, P1) **MVP** after T39
- [ ] `T41` Ação Copiar URL com token (TRA-UC02, P1) **MVP** after T40
- [ ] `T42` Ação Abrir pasta de logs (TRA-UC03, P2) after T40
- [ ] `T43` Ação Sair com shutdown graceful (TRA-UC04, P1) **MVP** after T40
- [ ] `T44` Tray Linux: StatusNotifierItem via D-Bus em Go puro (TRA-UC06, P2) [parallel] after T41, T42, T43
- [ ] `T45` Tray Windows: Shell_NotifyIcon via x/sys/windows (TRA-UC06, P2) [parallel] after T41, T42, T43
- [ ] `T46` Tray macOS: NSStatusItem via CGO/objc (TRA-UC06, P2) [parallel] after T41, T42, T43
- [ ] `T47` Packaging do tray: darwin em runner macOS e session-bus no Flatpak (setup, -) [parallel] after T40

## Changelog (features)
- `001-tray-icon` [approved] Tray icon com menu (abrir painel, copiar URL com token, abrir logs, sair) para o binário em sessões gráficas Linux, Windows e macOS. (adds: TRA-R01, TRA-R02, TRA-R03, TRA-R04, TRA-R05, TRA-R06, TRA-R07, TRA-R08, TRA-R09, TRA-R10; changes: DIST-R01, DIST-R09)

---
Gate status: OK
