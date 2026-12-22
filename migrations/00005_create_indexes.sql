-- +goose Up
-- Composite & foreign key indexes untuk isolasi multi-tenant, RBAC, dan performa CASCADE
CREATE INDEX idx_users_org ON users(organization_id);
CREATE INDEX idx_user_divisions_division_id ON user_divisions(division_id);

CREATE INDEX idx_documents_org_rbac ON documents(organization_id, status, access_level, division_id);
CREATE INDEX idx_documents_division_id ON documents(division_id);
CREATE INDEX idx_documents_uploaded_by ON documents(uploaded_by);

CREATE INDEX idx_chunks_org_doc ON document_chunks(organization_id, document_id);
CREATE INDEX idx_chunks_document_id ON document_chunks(document_id, chunk_index);

CREATE INDEX idx_chat_sessions_user ON chat_sessions(organization_id, user_id, updated_at DESC);
CREATE INDEX idx_chat_sessions_user_id ON chat_sessions(user_id);
CREATE INDEX idx_chat_messages_session_created ON chat_messages(session_id, created_at ASC);

CREATE INDEX idx_query_audit_logs_org_created ON query_audit_logs(organization_id, created_at DESC);
CREATE INDEX idx_query_audit_logs_user_id ON query_audit_logs(user_id);

CREATE INDEX idx_org_llm_settings_updated_by ON organization_llm_settings(updated_by);

-- Vector similarity search (HNSW cosine distance)
CREATE INDEX idx_chunks_embedding_hnsw ON document_chunks
USING hnsw (embedding vector_cosine_ops);

-- +goose Down
DROP INDEX IF EXISTS idx_chunks_embedding_hnsw;
DROP INDEX IF EXISTS idx_org_llm_settings_updated_by;
DROP INDEX IF EXISTS idx_query_audit_logs_user_id;
DROP INDEX IF EXISTS idx_query_audit_logs_org_created;
DROP INDEX IF EXISTS idx_chat_messages_session_created;
DROP INDEX IF EXISTS idx_chat_sessions_user_id;
DROP INDEX IF EXISTS idx_chat_sessions_user;
DROP INDEX IF EXISTS idx_chunks_document_id;
DROP INDEX IF EXISTS idx_chunks_org_doc;
DROP INDEX IF EXISTS idx_documents_uploaded_by;
DROP INDEX IF EXISTS idx_documents_division_id;
DROP INDEX IF EXISTS idx_documents_org_rbac;
DROP INDEX IF EXISTS idx_user_divisions_division_id;
DROP INDEX IF EXISTS idx_users_org;
