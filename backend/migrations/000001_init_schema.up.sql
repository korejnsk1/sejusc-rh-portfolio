-- ============================================================================
-- SEJUSC RH V4 — schema inicial (reorganizado a partir do sejusc_rh_v3)
--
-- Convenções adotadas:
--   * snake_case em todas as colunas/tabelas.
--   * `created_at` / `updated_at` em toda tabela (auditoria mínima).
--   * `deleted_at` (soft delete) nas tabelas de entidade principal, para
--     nunca perder histórico de servidores/estagiários por exclusão
--     acidental — consultas de aplicação sempre filtram `deleted_at IS NULL`.
--   * Campos sensíveis (CPF, RG, PIS, dados bancários, endereço, telefone,
--     contatos de emergência, salário) são armazenados APENAS na forma
--     criptografada (`*_enc`, AES-256-GCM feito em internal/crypto), nunca
--     em texto claro. Nunca existe uma coluna "cpf" de texto claro nesta
--     versão.
--   * Quando um campo criptografado precisa ser buscado ou ter unicidade
--     garantida (ex.: CPF), existe uma coluna irmã `*_hash` (blind index:
--     HMAC-SHA256 determinístico, ver internal/crypto.BlindIndex) com
--     índice único — permite `WHERE cpf_hash = ?` sem nunca decriptografar
--     em massa nem guardar o CPF em claro para indexação.
-- ============================================================================

SET NAMES utf8mb4;

-- ----------------------------------------------------------------------------
-- usuarios: contas de acesso ao sistema (era `usuarios`, senha em texto
-- claro varchar(50) no V3 — corrigido para hash bcrypt).
-- ----------------------------------------------------------------------------
CREATE TABLE usuarios (
    id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    nome                VARCHAR(150)    NOT NULL,
    matricula           VARCHAR(50)     NOT NULL,
    password_hash       VARCHAR(255)    NOT NULL COMMENT 'bcrypt, nunca texto claro',
    -- admin: superusuário (edita/vê tudo + gerencia contas de usuários).
    -- rh: edita e vê todos os dados de RH (funcionários, estagiários,
    --     documentos etc.), mas não gerencia contas de outros usuários.
    -- secretaria: vê tudo, somente leitura (nunca cria/edita/exclui).
    role                ENUM('admin','rh','secretaria') NOT NULL DEFAULT 'secretaria',
    cargo               VARCHAR(100)    DEFAULT NULL,
    cpf_enc             TEXT            DEFAULT NULL COMMENT 'AES-256-GCM, base64',
    cpf_hash            CHAR(64)        DEFAULT NULL COMMENT 'HMAC-SHA256 blind index do CPF',
    primeiro_acesso     TINYINT(1)      NOT NULL DEFAULT 1,
    termo_aceito        TINYINT(1)      NOT NULL DEFAULT 0,
    data_termo_aceito   DATETIME        DEFAULT NULL,
    ultimo_login_em     DATETIME        DEFAULT NULL,
    ativo               TINYINT(1)      NOT NULL DEFAULT 1,
    created_at          TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at          TIMESTAMP       NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_usuarios_matricula (matricula),
    UNIQUE KEY uq_usuarios_cpf_hash (cpf_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------------------------------------------------------
-- funcionarios: servidores efetivos/comissionados (era `funcionarios`).
-- ----------------------------------------------------------------------------
CREATE TABLE funcionarios (
    id                      BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,

    -- identificação funcional (não sensível)
    nome                    VARCHAR(150)    NOT NULL,
    matricula               VARCHAR(20)     DEFAULT NULL,
    vinculo                 ENUM('efetivo','comissionado') DEFAULT NULL,
    cargo                   VARCHAR(100)    DEFAULT NULL,
    funcao                  VARCHAR(100)    DEFAULT NULL,
    secretaria_lotacao      VARCHAR(255)    DEFAULT NULL,
    status                  ENUM('ativo','ferias','afastado','desligado') NOT NULL DEFAULT 'ativo',

    -- jornada
    horario_entrada         TIME            DEFAULT NULL,
    horario_saida           TIME            DEFAULT NULL,
    carga_horaria           VARCHAR(50)     DEFAULT NULL,
    descanso_semanal        VARCHAR(255)    DEFAULT NULL,

    -- dados pessoais sensíveis (criptografados)
    cpf_enc                 TEXT            DEFAULT NULL,
    cpf_hash                CHAR(64)        DEFAULT NULL,
    rg_enc                  TEXT            DEFAULT NULL,
    orgao_emissor_enc       TEXT            DEFAULT NULL,
    pis_enc                 TEXT            DEFAULT NULL,
    titulo_eleitor_enc      TEXT            DEFAULT NULL,
    zona_secao_enc          TEXT            DEFAULT NULL,
    endereco_enc            TEXT            DEFAULT NULL,
    telefone_enc            TEXT            DEFAULT NULL,
    contato_emergencia_enc  TEXT            DEFAULT NULL,
    nome_pai_enc            TEXT            DEFAULT NULL,
    nome_mae_enc            TEXT            DEFAULT NULL,
    carteira_profissional_enc TEXT          DEFAULT NULL,
    vencimento_salario_enc  TEXT            DEFAULT NULL COMMENT 'valor do vencimento/salário, criptografado',

    -- dados pessoais não sensíveis (mantidos em claro para filtros/relatórios)
    data_nascimento         DATE            DEFAULT NULL,
    sexo                    VARCHAR(20)     DEFAULT NULL,
    estado_civil            VARCHAR(50)     DEFAULT NULL,
    naturalidade             VARCHAR(100)    DEFAULT NULL,
    nacionalidade           VARCHAR(50)     DEFAULT NULL,
    raca                    VARCHAR(50)     DEFAULT NULL,
    tipo_sanguineo          VARCHAR(5)      DEFAULT NULL,
    estado                  VARCHAR(100)    DEFAULT 'AM',
    servico_militar         VARCHAR(50)     DEFAULT NULL,
    curso                   VARCHAR(255)    DEFAULT NULL,
    pdc                     TINYINT(1)      NOT NULL DEFAULT 0,
    pdc_tipo                VARCHAR(100)    DEFAULT NULL,
    outras_anotacoes        TEXT            DEFAULT NULL,

    -- datas de vínculo funcional
    data_admissao           DATE            DEFAULT NULL,
    data_posse              DATE            DEFAULT NULL,
    data_publicacao         DATE            DEFAULT NULL,
    data_nomeacao           DATE            DEFAULT NULL,
    doe_nomeacao             VARCHAR(50)     DEFAULT NULL,
    inicio_atividades       DATE            DEFAULT NULL,
    data_desligamento       DATE            DEFAULT NULL,
    doe_desligamento        VARCHAR(50)     DEFAULT NULL,
    ferias_inicio            DATETIME        DEFAULT NULL,
    ferias_final             DATETIME        DEFAULT NULL,

    cadastrado_por          BIGINT UNSIGNED DEFAULT NULL,

    created_at              TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at              TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at               TIMESTAMP       NULL DEFAULT NULL,

    PRIMARY KEY (id),
    UNIQUE KEY uq_funcionarios_cpf_hash (cpf_hash),
    KEY idx_funcionarios_cadastrado_por (cadastrado_por),
    KEY idx_funcionarios_status (status),
    KEY idx_funcionarios_matricula (matricula),
    CONSTRAINT fk_funcionarios_cadastrado_por FOREIGN KEY (cadastrado_por) REFERENCES usuarios (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------------------------------------------------------
-- estagiarios (era `estagiarios`). No V3 não havia CPF nem chave estrangeira
-- explícita para o cadastrante; ambos adicionados aqui.
-- ----------------------------------------------------------------------------
CREATE TABLE estagiarios (
    id                          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,

    nome                        VARCHAR(150)    NOT NULL,
    cargo                       VARCHAR(100)    DEFAULT NULL,
    secretaria_lotacao          VARCHAR(255)    DEFAULT NULL,
    curso                       VARCHAR(255)    DEFAULT NULL,
    ra_enc                      TEXT            DEFAULT NULL COMMENT 'registro acadêmico, criptografado',
    periodo_ano                 VARCHAR(50)     DEFAULT NULL,
    turno_modalidade            VARCHAR(100)    DEFAULT NULL,
    data_inicio_curso           DATE            DEFAULT NULL,
    data_fim_curso              DATE            DEFAULT NULL,

    inicio_contrato             DATE            DEFAULT NULL,
    final_contrato               DATE            DEFAULT NULL,
    data_inicio_estagio          DATE            DEFAULT NULL,
    data_fim_estagio             DATE            DEFAULT NULL,
    horario                     VARCHAR(50)     DEFAULT NULL,
    horario_entrada             VARCHAR(45)     DEFAULT NULL,
    horario_saida               VARCHAR(45)     DEFAULT NULL,
    recesso_inicio               DATE            DEFAULT NULL,
    recesso_final                DATE            DEFAULT NULL,
    status                      VARCHAR(45)     NOT NULL DEFAULT 'ativo',

    cpf_enc                     TEXT            DEFAULT NULL,
    cpf_hash                    CHAR(64)        DEFAULT NULL,
    etnia_raca                  VARCHAR(50)     DEFAULT NULL,
    tipo_sanguineo              VARCHAR(10)     DEFAULT NULL,
    estado_civil                VARCHAR(50)     DEFAULT NULL,
    pcd                         TINYINT(1)      NOT NULL DEFAULT 0,
    tipo_deficiencia            VARCHAR(100)    DEFAULT NULL,
    laudo_medico                TINYINT(1)      NOT NULL DEFAULT 0,

    nome_emergencia_enc         TEXT            DEFAULT NULL,
    parentesco_emergencia       VARCHAR(100)    DEFAULT NULL,
    contato_emergencia_enc      TEXT            DEFAULT NULL,

    banco_enc                   TEXT            DEFAULT NULL,
    agencia_enc                  TEXT            DEFAULT NULL,
    conta_corrente_enc           TEXT            DEFAULT NULL,
    valor_bolsa_enc              TEXT            DEFAULT NULL,
    auxilio_transporte_enc       TEXT            DEFAULT NULL,

    cadastrado_por               BIGINT UNSIGNED DEFAULT NULL,

    created_at                   TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at                   TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at                    TIMESTAMP       NULL DEFAULT NULL,

    PRIMARY KEY (id),
    UNIQUE KEY uq_estagiarios_cpf_hash (cpf_hash),
    KEY idx_estagiarios_cadastrado_por (cadastrado_por),
    CONSTRAINT fk_estagiarios_cadastrado_por FOREIGN KEY (cadastrado_por) REFERENCES usuarios (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------------------------------------------------------
-- beneficiarios (dependentes de funcionários)
-- ----------------------------------------------------------------------------
CREATE TABLE beneficiarios (
    id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    funcionario_id      BIGINT UNSIGNED NOT NULL,
    nome                VARCHAR(150)    NOT NULL,
    parentesco          VARCHAR(100)    DEFAULT NULL,
    data_nascimento     DATE            DEFAULT NULL,
    created_at          TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_beneficiarios_funcionario_id (funcionario_id),
    CONSTRAINT fk_beneficiarios_funcionario FOREIGN KEY (funcionario_id) REFERENCES funcionarios (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------------------------------------------------------
-- funcionario_ferias / funcionario_transferencias: históricos 1:N
-- ----------------------------------------------------------------------------
CREATE TABLE funcionario_ferias (
    id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    funcionario_id      BIGINT UNSIGNED NOT NULL,
    periodo_aquisicao   VARCHAR(255)    DEFAULT NULL,
    periodo_utilizacao  VARCHAR(255)    DEFAULT NULL,
    created_at          TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_funcionario_ferias_funcionario_id (funcionario_id),
    CONSTRAINT fk_funcionario_ferias_funcionario FOREIGN KEY (funcionario_id) REFERENCES funcionarios (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE funcionario_transferencias (
    id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    funcionario_id      BIGINT UNSIGNED NOT NULL,
    data_transferencia  DATE            DEFAULT NULL,
    de_lotacao          VARCHAR(255)    DEFAULT NULL,
    para_lotacao        VARCHAR(255)    DEFAULT NULL,
    created_at          TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_funcionario_transferencias_funcionario_id (funcionario_id),
    CONSTRAINT fk_funcionario_transferencias_funcionario FOREIGN KEY (funcionario_id) REFERENCES funcionarios (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------------------------------------------------------
-- documentos: uploads vinculados a um funcionário OU estagiário.
-- Adicionado checksum_sha256 para verificar integridade do arquivo em disco.
-- ----------------------------------------------------------------------------
CREATE TABLE documentos (
    id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    nome_original       VARCHAR(255)    NOT NULL,
    nome_armazenado     VARCHAR(255)    NOT NULL,
    caminho_arquivo     VARCHAR(512)    NOT NULL,
    checksum_sha256     CHAR(64)        DEFAULT NULL,
    tipo_documento      VARCHAR(100)    DEFAULT NULL,
    funcionario_id      BIGINT UNSIGNED DEFAULT NULL,
    estagiario_id       BIGINT UNSIGNED DEFAULT NULL,
    status              ENUM('ativo','arquivado','removido') NOT NULL DEFAULT 'ativo',
    enviado_por         BIGINT UNSIGNED DEFAULT NULL,
    created_at          TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_documentos_nome_armazenado (nome_armazenado),
    KEY idx_documentos_funcionario_id (funcionario_id),
    KEY idx_documentos_estagiario_id (estagiario_id),
    CONSTRAINT fk_documentos_funcionario FOREIGN KEY (funcionario_id) REFERENCES funcionarios (id) ON DELETE CASCADE,
    CONSTRAINT fk_documentos_estagiario FOREIGN KEY (estagiario_id) REFERENCES estagiarios (id) ON DELETE CASCADE,
    CONSTRAINT fk_documentos_enviado_por FOREIGN KEY (enviado_por) REFERENCES usuarios (id) ON DELETE SET NULL,
    CONSTRAINT chk_documentos_dono CHECK (funcionario_id IS NOT NULL OR estagiario_id IS NOT NULL)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------------------------------------------------------
-- arquivos_pdf / arquivos_zip: artefatos gerados (frequência em PDF/ZIP)
-- ----------------------------------------------------------------------------
CREATE TABLE arquivos_pdf (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    funcionario_id  BIGINT UNSIGNED NOT NULL,
    caminho_pdf     VARCHAR(255)    NOT NULL,
    created_at      TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_arquivos_pdf_funcionario_id (funcionario_id),
    CONSTRAINT fk_arquivos_pdf_funcionario FOREIGN KEY (funcionario_id) REFERENCES funcionarios (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE arquivos_zip (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    mes             VARCHAR(50)     NOT NULL,
    ano             VARCHAR(4)      DEFAULT NULL,
    setor           VARCHAR(50)     DEFAULT NULL,
    tipo            VARCHAR(50)     DEFAULT NULL,
    nome            VARCHAR(255)    DEFAULT NULL,
    caminho_zip     VARCHAR(255)    NOT NULL,
    created_at      TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------------------------------------------------------
-- feriados_municipais
-- ----------------------------------------------------------------------------
CREATE TABLE feriados_municipais (
    id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    estado              VARCHAR(100)    NOT NULL,
    data                DATE            NOT NULL,
    descricao           VARCHAR(255)    NOT NULL DEFAULT 'Feriado Municipal',
    ponto_facultativo   TINYINT(1)      NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE KEY uq_feriados_estado_data (estado, data)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------------------------------------------------------
-- document_templates (era `template`): modelos de documento em blob
-- ----------------------------------------------------------------------------
CREATE TABLE document_templates (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    nome            VARCHAR(255)    NOT NULL,
    tipo            VARCHAR(100)    DEFAULT NULL,
    conteudo        LONGBLOB        NOT NULL,
    criado_por      BIGINT UNSIGNED DEFAULT NULL,
    created_at      TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    CONSTRAINT fk_document_templates_criado_por FOREIGN KEY (criado_por) REFERENCES usuarios (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------------------------------------------------------
-- audit_logs (era `historico_logs`, texto livre): trilha de auditoria
-- estruturada — quem fez o quê, em qual registro, de onde.
-- ----------------------------------------------------------------------------
CREATE TABLE audit_logs (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    usuario_id      BIGINT UNSIGNED DEFAULT NULL,
    acao            VARCHAR(100)    NOT NULL COMMENT 'ex.: criar, atualizar, excluir, login, exportar',
    entidade        VARCHAR(100)    NOT NULL COMMENT 'ex.: funcionario, estagiario, documento',
    entidade_id     BIGINT UNSIGNED DEFAULT NULL,
    mensagem        VARCHAR(255)    DEFAULT NULL,
    dados_anteriores JSON           DEFAULT NULL,
    dados_novos      JSON           DEFAULT NULL,
    ip_address      VARCHAR(45)     DEFAULT NULL,
    user_agent      VARCHAR(255)    DEFAULT NULL,
    created_at      TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_audit_logs_usuario_id (usuario_id),
    KEY idx_audit_logs_entidade (entidade, entidade_id),
    KEY idx_audit_logs_created_at (created_at),
    CONSTRAINT fk_audit_logs_usuario FOREIGN KEY (usuario_id) REFERENCES usuarios (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
