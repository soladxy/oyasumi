-- 幂等表结构初始化脚本：通过 go:embed 打包进应用二进制，每次启动时在事务内执行。
-- 新增表/索引/注释请追加到本文件，并保持可重复执行（IF NOT EXISTS / WHERE NOT EXISTS）。

CREATE TABLE IF NOT EXISTS app_test (
    id         BIGSERIAL PRIMARY KEY,
    note       TEXT        NOT NULL DEFAULT 'ok',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO app_test (note)
SELECT 'initialized on startup'
WHERE NOT EXISTS (SELECT 1 FROM app_test);

CREATE TABLE IF NOT EXISTS request_stat (
    id         BIGSERIAL PRIMARY KEY,
    stat_date  VARCHAR(8)  NOT NULL,
    path       TEXT        NOT NULL,
    ip         VARCHAR(64) NOT NULL,
    requests   BIGINT      NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_request_stat_date_path_ip ON request_stat (stat_date, path, ip);
CREATE INDEX IF NOT EXISTS idx_request_stat_path_date ON request_stat (path, stat_date);
CREATE INDEX IF NOT EXISTS idx_request_stat_ip_date ON request_stat (ip, stat_date);

COMMENT ON TABLE request_stat IS '请求访问统计表';
COMMENT ON COLUMN request_stat.id IS '主键';
COMMENT ON COLUMN request_stat.stat_date IS '统计日期';
COMMENT ON COLUMN request_stat.path IS '请求URL路径';
COMMENT ON COLUMN request_stat.ip IS '访问者IP';
COMMENT ON COLUMN request_stat.requests IS '当天请求次数';
COMMENT ON COLUMN request_stat.created_at IS '创建时间';
COMMENT ON COLUMN request_stat.updated_at IS '最后访问时间';
