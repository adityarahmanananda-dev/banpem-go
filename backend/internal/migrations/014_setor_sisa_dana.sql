-- 014_setor_sisa_dana.sql : penyetoran sisa dana hibah.
CREATE TABLE IF NOT EXISTS setor_sisa_dana (
  id BIGSERIAL PRIMARY KEY,
  bantuan_id BIGINT NOT NULL REFERENCES bantuan(id) ON DELETE CASCADE,
  tanggal DATE NOT NULL,
  ntbn TEXT NOT NULL DEFAULT '',
  ntpn TEXT NOT NULL DEFAULT '',
  uraian TEXT NOT NULL DEFAULT '',
  nominal BIGINT NOT NULL DEFAULT 0,
  bku_ledger_id BIGINT,
  bank_ledger_id BIGINT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_setor_sisa_dana_bantuan ON setor_sisa_dana(bantuan_id);
