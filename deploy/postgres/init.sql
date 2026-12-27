-- PostgreSQL 首次初始化时自动执行（仅在数据卷为空时运行）
CREATE TABLE IF NOT EXISTS app_test (
    id         BIGSERIAL PRIMARY KEY,
    note       TEXT        NOT NULL DEFAULT 'ok',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO app_test (note) VALUES ('initialized by docker-entrypoint');
