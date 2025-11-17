SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: scans; Type: TABLE; Schema: public; Owner: admin
--

CREATE TABLE public.scans (
    id bigint NOT NULL,
    ip text NOT NULL,
    port integer NOT NULL,
    service text NOT NULL,
    ts bigint NOT NULL,
    data_version integer NOT NULL,
    data text NOT NULL
);


ALTER TABLE public.scans OWNER TO admin;

--
-- Name: scans_id_seq; Type: SEQUENCE; Schema: public; Owner: admin
--

CREATE SEQUENCE public.scans_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.scans_id_seq OWNER TO admin;

--
-- Name: scans_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: admin
--

ALTER SEQUENCE public.scans_id_seq OWNED BY public.scans.id;


--
-- Name: scans id; Type: DEFAULT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.scans ALTER COLUMN id SET DEFAULT nextval('public.scans_id_seq'::regclass);


--
-- Name: scans scans_pkey; Type: CONSTRAINT; Schema: public; Owner: admin
--

ALTER TABLE ONLY public.scans
    ADD CONSTRAINT scans_pkey PRIMARY KEY (id);