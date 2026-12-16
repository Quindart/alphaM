CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS unaccent;
CREATE SCHEMA IF NOT EXISTS core;
CREATE SCHEMA IF NOT EXISTS analysis;
CREATE ROLE alpham_api LOGIN PASSWORD 'alpham_api';
CREATE ROLE alpham_analysis LOGIN PASSWORD 'alpham_analysis';
REVOKE ALL ON SCHEMA public FROM PUBLIC;
GRANT USAGE, CREATE ON SCHEMA core TO alpham_api;
GRANT USAGE, CREATE ON SCHEMA analysis TO alpham_analysis;
ALTER ROLE alpham_api SET search_path = core;
ALTER ROLE alpham_analysis SET search_path = analysis, public;
GRANT USAGE ON SCHEMA public TO alpham_analysis; -- kiểu vector nằm ở public
