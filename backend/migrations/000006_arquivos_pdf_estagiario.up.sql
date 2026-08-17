-- `arquivos_pdf` (folhas de frequência de FUNCIONÁRIO) tem
-- funcionario_id NOT NULL com FK própria — não dá pra reaproveitar pra
-- estagiário sem tornar a coluna nullable e perder a garantia de FK
-- direta. Mesma decisão já tomada antes neste projeto (setores como
-- tabela própria em vez de reformar uma coluna existente): tabela nova,
-- espelhando `arquivos_pdf` exatamente, só trocando o dono.
CREATE TABLE arquivos_pdf_estagiario (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    estagiario_id   BIGINT UNSIGNED NOT NULL,
    caminho_pdf     VARCHAR(255)    NOT NULL,
    created_at      TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_arquivos_pdf_estagiario_estagiario_id (estagiario_id),
    CONSTRAINT fk_arquivos_pdf_estagiario_estagiario FOREIGN KEY (estagiario_id) REFERENCES estagiarios (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
