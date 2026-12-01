# koron/win2msys-agent

[![PkgGoDev](https://pkg.go.dev/badge/github.com/koron/win2msys-agent)](https://pkg.go.dev/github.com/koron/win2msys-agent)
[![Actions/Go](https://github.com/koron/win2msys-agent/actions/workflows/go.yml/badge.svg)](https://github.com/koron/win2msys-agent/actions/workflows/go.yml)
[![Ask DeepWiki](https://deepwiki.com/badge.svg)](https://deepwiki.com/koron/win2msys-agent)

Windows 付属の OpenSSH の ssh-agent を MSYS2 の ssh から利用するリレーエージェント

実行すると、名前付きパイプ `\\.\pipe\openssh-ssh-agent` を
MSYS2 の UNIX ドメインソケット `win2msys.sock` としてブリッジする。

環境変数 `SSH_AUTH_SOCK` にこの `win2msys.sock` を設定すれば、
MSYS2 の ssh が利用できるようになる。
