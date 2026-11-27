# ADR 0001 — Fundação técnica da plataforma

## Status
Aceita no encerramento do Módulo 01, após verificação local.

## Contexto
O Sisdeve - Agro precisa de uma base HTTP e de persistência que possa evoluir por módulos de negócio, com testes automatizados e configuração independente do ambiente.

## Decisões
- Go 1.27.4, módulo github.com/devjuniorhanun/sisdeve-agro-go, com entrada em cmd/api e componentes técnicos em internal/platform.
- net/http e ServeMux para o transporte HTTP, com limites de tempo e encerramento gracioso.
- Contrato JSON para respostas e erros; middlewares de acesso e recuperação com log/slog, sem registrar credenciais.
- Configuração por variáveis de ambiente, .env local ignorado pelo Git e .env.example versionado.
- PostgreSQL 18 Alpine em Docker Compose no desenvolvimento, volume persistente em /var/lib/postgresql e porta publicada no loopback. Conta da aplicação distinta da conta administrativa.
- pgxpool para gerenciar conexões; GET /health verifica o processo e GET /ready verifica a conectividade com o banco.
- Goose CLI para migrations SQL explícitas, numeradas sequencialmente; schema agro para tabelas de negócio e histórico no schema public.
- TDD para comportamentos Go, REST Client para verificação HTTP e Makefile para execução, verificações e migrations.

## Alternativas consideradas
- Framework HTTP externo: adiado em favor da biblioteca padrão.
- Migrations automáticas na inicialização da API: rejeitadas para separar mudanças estruturais da execução do serviço.
- Banco instalado diretamente no host: substituído pelo container para facilitar a reprodução do ambiente local.

## Consequências
- A aplicação depende do PostgreSQL disponível na inicialização; durante a execução, /ready informa indisponibilidade.
- O operador deve aplicar as migrations antes de iniciar uma versão que dependa delas. Readiness não valida a versão das migrations.
- As configurações de desenvolvimento não substituem políticas de produção: TLS, privilégios mínimos, backups e gestão de segredos devem ser configurados no ambiente de implantação.
- Alterações futuras relevantes serão registradas em novas ADRs ao concluir seus módulos, preservando o histórico.
