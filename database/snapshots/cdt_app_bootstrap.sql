-- Standalone bootstrap snapshot generated from the current cdt_app database.
-- Restore only into an empty database; this file is intentionally outside migrations/*.sql.
-- Includes selected master data; excludes users, sessions, and transactional documents.
-- Audit actor IDs are cleared and company logo_path is reset; upload files are not included.

BEGIN;
--
-- PostgreSQL database dump
--

\restrict ituiEPEu4nh2azbC48WH7gokzucR1wNm8TNqOkiIUhDAz5a2k5epVdaIcn22leS

-- Dumped from database version 17.12
-- Dumped by pg_dump version 18.6 (Ubuntu 18.6-0ubuntu0.26.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: cdt; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA cdt;


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: companies; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.companies (
    id bigint NOT NULL,
    name character varying(200) NOT NULL,
    address text DEFAULT ''::text NOT NULL,
    phone character varying(50) DEFAULT ''::character varying NOT NULL,
    email character varying(150) DEFAULT ''::character varying NOT NULL,
    npwp character varying(50) DEFAULT ''::character varying NOT NULL,
    director_name character varying(150) DEFAULT ''::character varying NOT NULL,
    director_title character varying(100) DEFAULT ''::character varying NOT NULL,
    bank_name character varying(100) DEFAULT ''::character varying NOT NULL,
    bank_account_no character varying(100) DEFAULT ''::character varying NOT NULL,
    bank_account_name character varying(150) DEFAULT ''::character varying NOT NULL,
    legal_notes text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint,
    updated_by bigint,
    logo_path text DEFAULT ''::text NOT NULL
);
ALTER TABLE ONLY cdt.companies ALTER COLUMN id SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN name SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN address SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN phone SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN email SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN npwp SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN director_name SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN director_title SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN bank_name SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN bank_account_no SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN bank_account_name SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN legal_notes SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN created_at SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN updated_at SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN created_by SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN updated_by SET (pg_attver=235178088);
ALTER TABLE ONLY cdt.companies ALTER COLUMN logo_path SET (pg_attver=2298491192);


--
-- Name: companies_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.companies_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: companies_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.companies_id_seq OWNED BY cdt.companies.id;


--
-- Name: customers; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.customers (
    id bigint NOT NULL,
    customer_code character varying(32) NOT NULL,
    name character varying(200) NOT NULL,
    address text DEFAULT ''::text NOT NULL,
    pic character varying(150) DEFAULT ''::character varying NOT NULL,
    phone character varying(50) DEFAULT ''::character varying NOT NULL,
    mobile character varying(50) DEFAULT ''::character varying NOT NULL,
    email character varying(150) DEFAULT ''::character varying NOT NULL,
    notes text DEFAULT ''::text NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint,
    updated_by bigint
);
ALTER TABLE ONLY cdt.customers ALTER COLUMN id SET (pg_attver=235282584);
ALTER TABLE ONLY cdt.customers ALTER COLUMN customer_code SET (pg_attver=235282584);
ALTER TABLE ONLY cdt.customers ALTER COLUMN name SET (pg_attver=235282584);
ALTER TABLE ONLY cdt.customers ALTER COLUMN address SET (pg_attver=235282584);
ALTER TABLE ONLY cdt.customers ALTER COLUMN pic SET (pg_attver=235282584);
ALTER TABLE ONLY cdt.customers ALTER COLUMN phone SET (pg_attver=235282584);
ALTER TABLE ONLY cdt.customers ALTER COLUMN mobile SET (pg_attver=235282584);
ALTER TABLE ONLY cdt.customers ALTER COLUMN email SET (pg_attver=235282584);
ALTER TABLE ONLY cdt.customers ALTER COLUMN notes SET (pg_attver=235282584);
ALTER TABLE ONLY cdt.customers ALTER COLUMN is_active SET (pg_attver=235282584);
ALTER TABLE ONLY cdt.customers ALTER COLUMN created_at SET (pg_attver=235282584);
ALTER TABLE ONLY cdt.customers ALTER COLUMN updated_at SET (pg_attver=235282584);
ALTER TABLE ONLY cdt.customers ALTER COLUMN created_by SET (pg_attver=235282584);
ALTER TABLE ONLY cdt.customers ALTER COLUMN updated_by SET (pg_attver=235282584);


--
-- Name: customers_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.customers_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: customers_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.customers_id_seq OWNED BY cdt.customers.id;


--
-- Name: delivery_note_items; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.delivery_note_items (
    id bigint NOT NULL,
    dn_id bigint NOT NULL,
    so_item_id bigint NOT NULL,
    product_id bigint NOT NULL,
    qty integer NOT NULL,
    CONSTRAINT delivery_note_items_qty_check CHECK ((qty > 0))
);
ALTER TABLE ONLY cdt.delivery_note_items ALTER COLUMN id SET (pg_attver=235817472);
ALTER TABLE ONLY cdt.delivery_note_items ALTER COLUMN dn_id SET (pg_attver=235817472);
ALTER TABLE ONLY cdt.delivery_note_items ALTER COLUMN so_item_id SET (pg_attver=235817472);
ALTER TABLE ONLY cdt.delivery_note_items ALTER COLUMN product_id SET (pg_attver=235817472);
ALTER TABLE ONLY cdt.delivery_note_items ALTER COLUMN qty SET (pg_attver=235817472);


--
-- Name: delivery_note_items_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.delivery_note_items_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: delivery_note_items_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.delivery_note_items_id_seq OWNED BY cdt.delivery_note_items.id;


--
-- Name: delivery_notes; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.delivery_notes (
    id bigint NOT NULL,
    dn_number character varying(32) NOT NULL,
    dn_date date NOT NULL,
    so_id bigint NOT NULL,
    status character varying(32) DEFAULT 'On Delivery'::character varying NOT NULL,
    delivered_at timestamp with time zone,
    cancel_reason text DEFAULT ''::text NOT NULL,
    notes text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint,
    updated_by bigint,
    delivery_date date DEFAULT ((now() AT TIME ZONE 'Asia/Jakarta'::text))::date NOT NULL,
    courier_name text DEFAULT ''::text NOT NULL,
    CONSTRAINT delivery_notes_status_check CHECK (((status)::text = ANY ((ARRAY['On Delivery'::character varying, 'Delivered'::character varying, 'Cancelled'::character varying])::text[])))
);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN id SET (pg_attver=235771608);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN dn_number SET (pg_attver=235771608);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN dn_date SET (pg_attver=235771608);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN so_id SET (pg_attver=235771608);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN status SET (pg_attver=235771608);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN delivered_at SET (pg_attver=235771608);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN cancel_reason SET (pg_attver=235771608);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN notes SET (pg_attver=235771608);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN created_at SET (pg_attver=235771608);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN updated_at SET (pg_attver=235771608);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN created_by SET (pg_attver=235771608);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN updated_by SET (pg_attver=235771608);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN delivery_date SET (pg_attver=1409331808);
ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN courier_name SET (pg_attver=1409333856);


--
-- Name: delivery_notes_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.delivery_notes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: delivery_notes_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.delivery_notes_id_seq OWNED BY cdt.delivery_notes.id;


--
-- Name: document_sequences; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.document_sequences (
    prefix character varying(10) NOT NULL,
    period_key character varying(8) NOT NULL,
    last_serial integer DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);
ALTER TABLE ONLY cdt.document_sequences ALTER COLUMN prefix SET (pg_attver=234956232);
ALTER TABLE ONLY cdt.document_sequences ALTER COLUMN period_key SET (pg_attver=234956232);
ALTER TABLE ONLY cdt.document_sequences ALTER COLUMN last_serial SET (pg_attver=234956232);
ALTER TABLE ONLY cdt.document_sequences ALTER COLUMN updated_at SET (pg_attver=234956232);


--
-- Name: modules; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.modules (
    code character varying(64) NOT NULL,
    name character varying(100) NOT NULL,
    menu_group character varying(64) NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL
);
ALTER TABLE ONLY cdt.modules ALTER COLUMN code SET (pg_attver=235104080);
ALTER TABLE ONLY cdt.modules ALTER COLUMN name SET (pg_attver=235104080);
ALTER TABLE ONLY cdt.modules ALTER COLUMN menu_group SET (pg_attver=235104080);
ALTER TABLE ONLY cdt.modules ALTER COLUMN sort_order SET (pg_attver=235104080);


--
-- Name: product_prices; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.product_prices (
    id bigint NOT NULL,
    product_id bigint NOT NULL,
    buy_price numeric(15,2) DEFAULT 0 NOT NULL,
    margin_percent numeric(6,2) DEFAULT 0 NOT NULL,
    sell_price numeric(15,2) DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint,
    updated_by bigint,
    CONSTRAINT product_prices_buy_price_check CHECK ((buy_price >= (0)::numeric)),
    CONSTRAINT product_prices_margin_percent_check CHECK ((margin_percent >= (0)::numeric)),
    CONSTRAINT product_prices_sell_price_check CHECK ((sell_price >= (0)::numeric))
);
ALTER TABLE ONLY cdt.product_prices ALTER COLUMN id SET (pg_attver=235365728);
ALTER TABLE ONLY cdt.product_prices ALTER COLUMN product_id SET (pg_attver=235365728);
ALTER TABLE ONLY cdt.product_prices ALTER COLUMN buy_price SET (pg_attver=235365728);
ALTER TABLE ONLY cdt.product_prices ALTER COLUMN margin_percent SET (pg_attver=235365728);
ALTER TABLE ONLY cdt.product_prices ALTER COLUMN sell_price SET (pg_attver=235365728);
ALTER TABLE ONLY cdt.product_prices ALTER COLUMN created_at SET (pg_attver=235365728);
ALTER TABLE ONLY cdt.product_prices ALTER COLUMN updated_at SET (pg_attver=235365728);
ALTER TABLE ONLY cdt.product_prices ALTER COLUMN created_by SET (pg_attver=235365728);
ALTER TABLE ONLY cdt.product_prices ALTER COLUMN updated_by SET (pg_attver=235365728);


--
-- Name: product_prices_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.product_prices_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: product_prices_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.product_prices_id_seq OWNED BY cdt.product_prices.id;


--
-- Name: products; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.products (
    id bigint NOT NULL,
    product_code character varying(32) NOT NULL,
    name character varying(200) NOT NULL,
    vendor_id bigint NOT NULL,
    category character varying(100) DEFAULT ''::character varying NOT NULL,
    unit character varying(50) DEFAULT ''::character varying NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint,
    updated_by bigint
);
ALTER TABLE ONLY cdt.products ALTER COLUMN id SET (pg_attver=235327784);
ALTER TABLE ONLY cdt.products ALTER COLUMN product_code SET (pg_attver=235327784);
ALTER TABLE ONLY cdt.products ALTER COLUMN name SET (pg_attver=235327784);
ALTER TABLE ONLY cdt.products ALTER COLUMN vendor_id SET (pg_attver=235327784);
ALTER TABLE ONLY cdt.products ALTER COLUMN category SET (pg_attver=235327784);
ALTER TABLE ONLY cdt.products ALTER COLUMN unit SET (pg_attver=235327784);
ALTER TABLE ONLY cdt.products ALTER COLUMN is_active SET (pg_attver=235327784);
ALTER TABLE ONLY cdt.products ALTER COLUMN created_at SET (pg_attver=235327784);
ALTER TABLE ONLY cdt.products ALTER COLUMN updated_at SET (pg_attver=235327784);
ALTER TABLE ONLY cdt.products ALTER COLUMN created_by SET (pg_attver=235327784);
ALTER TABLE ONLY cdt.products ALTER COLUMN updated_by SET (pg_attver=235327784);


--
-- Name: products_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.products_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: products_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.products_id_seq OWNED BY cdt.products.id;


--
-- Name: purchase_order_items; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.purchase_order_items (
    id bigint NOT NULL,
    po_id bigint NOT NULL,
    product_id bigint NOT NULL,
    qty integer NOT NULL,
    received_good_qty integer DEFAULT 0 NOT NULL,
    received_defective_qty integer DEFAULT 0 NOT NULL,
    unit_buy_price numeric(15,2) NOT NULL,
    subtotal numeric(15,2) NOT NULL,
    CONSTRAINT purchase_order_items_qty_check CHECK ((qty > 0)),
    CONSTRAINT purchase_order_items_received_defective_qty_check CHECK ((received_defective_qty >= 0)),
    CONSTRAINT purchase_order_items_received_good_qty_check CHECK ((received_good_qty >= 0)),
    CONSTRAINT purchase_order_items_subtotal_check CHECK ((subtotal >= (0)::numeric)),
    CONSTRAINT purchase_order_items_unit_buy_price_check CHECK ((unit_buy_price >= (0)::numeric))
);
ALTER TABLE ONLY cdt.purchase_order_items ALTER COLUMN id SET (pg_attver=235639984);
ALTER TABLE ONLY cdt.purchase_order_items ALTER COLUMN po_id SET (pg_attver=235639984);
ALTER TABLE ONLY cdt.purchase_order_items ALTER COLUMN product_id SET (pg_attver=235639984);
ALTER TABLE ONLY cdt.purchase_order_items ALTER COLUMN qty SET (pg_attver=235639984);
ALTER TABLE ONLY cdt.purchase_order_items ALTER COLUMN received_good_qty SET (pg_attver=235639984);
ALTER TABLE ONLY cdt.purchase_order_items ALTER COLUMN received_defective_qty SET (pg_attver=235639984);
ALTER TABLE ONLY cdt.purchase_order_items ALTER COLUMN unit_buy_price SET (pg_attver=235639984);
ALTER TABLE ONLY cdt.purchase_order_items ALTER COLUMN subtotal SET (pg_attver=235639984);


--
-- Name: purchase_order_items_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.purchase_order_items_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: purchase_order_items_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.purchase_order_items_id_seq OWNED BY cdt.purchase_order_items.id;


--
-- Name: purchase_orders; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.purchase_orders (
    id bigint NOT NULL,
    po_number character varying(32) NOT NULL,
    po_date date NOT NULL,
    po_type character varying(32) NOT NULL,
    so_id bigint,
    vendor_id bigint NOT NULL,
    approval_status character varying(32) DEFAULT 'Pending'::character varying NOT NULL,
    receipt_status character varying(32) DEFAULT 'Open'::character varying NOT NULL,
    total_amount numeric(15,2) DEFAULT 0 NOT NULL,
    approved_by bigint,
    approved_at timestamp with time zone,
    cancel_reason text DEFAULT ''::text NOT NULL,
    notes text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint,
    updated_by bigint,
    rejection_reason text DEFAULT ''::text NOT NULL,
    CONSTRAINT purchase_orders_approval_status_check CHECK (((approval_status)::text = ANY ((ARRAY['Pending'::character varying, 'Approved'::character varying, 'Rejected'::character varying, 'Cancelled'::character varying])::text[]))),
    CONSTRAINT purchase_orders_po_type_check CHECK (((po_type)::text = ANY ((ARRAY['SO_LINKED'::character varying, 'STOCK_INVENTORY'::character varying])::text[]))),
    CONSTRAINT purchase_orders_receipt_status_check CHECK (((receipt_status)::text = ANY ((ARRAY['Open'::character varying, 'Partial'::character varying, 'Completed'::character varying])::text[])))
);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN id SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN po_number SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN po_date SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN po_type SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN so_id SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN vendor_id SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN approval_status SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN receipt_status SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN total_amount SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN approved_by SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN approved_at SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN cancel_reason SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN notes SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN created_at SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN updated_at SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN created_by SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN updated_by SET (pg_attver=235579064);
ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN rejection_reason SET (pg_attver=1409286232);


--
-- Name: purchase_orders_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.purchase_orders_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: purchase_orders_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.purchase_orders_id_seq OWNED BY cdt.purchase_orders.id;


--
-- Name: receive_note_items; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.receive_note_items (
    id bigint NOT NULL,
    rn_id bigint NOT NULL,
    po_item_id bigint NOT NULL,
    product_id bigint NOT NULL,
    good_qty integer DEFAULT 0 NOT NULL,
    defective_qty integer DEFAULT 0 NOT NULL,
    notes text DEFAULT ''::text NOT NULL,
    CONSTRAINT receive_note_items_defective_qty_check CHECK ((defective_qty >= 0)),
    CONSTRAINT receive_note_items_good_qty_check CHECK ((good_qty >= 0))
);
ALTER TABLE ONLY cdt.receive_note_items ALTER COLUMN id SET (pg_attver=235731480);
ALTER TABLE ONLY cdt.receive_note_items ALTER COLUMN rn_id SET (pg_attver=235731480);
ALTER TABLE ONLY cdt.receive_note_items ALTER COLUMN po_item_id SET (pg_attver=235731480);
ALTER TABLE ONLY cdt.receive_note_items ALTER COLUMN product_id SET (pg_attver=235731480);
ALTER TABLE ONLY cdt.receive_note_items ALTER COLUMN good_qty SET (pg_attver=235731480);
ALTER TABLE ONLY cdt.receive_note_items ALTER COLUMN defective_qty SET (pg_attver=235731480);
ALTER TABLE ONLY cdt.receive_note_items ALTER COLUMN notes SET (pg_attver=1409305376);


--
-- Name: receive_note_items_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.receive_note_items_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: receive_note_items_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.receive_note_items_id_seq OWNED BY cdt.receive_note_items.id;


--
-- Name: receive_notes; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.receive_notes (
    id bigint NOT NULL,
    rn_number character varying(32) NOT NULL,
    rn_date date NOT NULL,
    po_id bigint NOT NULL,
    status character varying(32) DEFAULT 'Posted'::character varying NOT NULL,
    cancel_reason text DEFAULT ''::text NOT NULL,
    notes text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint,
    updated_by bigint,
    surat_jalan_vendor character varying(100) DEFAULT ''::character varying NOT NULL,
    CONSTRAINT receive_notes_status_check CHECK (((status)::text = ANY ((ARRAY['Posted'::character varying, 'Cancelled'::character varying])::text[])))
);
ALTER TABLE ONLY cdt.receive_notes ALTER COLUMN id SET (pg_attver=235686008);
ALTER TABLE ONLY cdt.receive_notes ALTER COLUMN rn_number SET (pg_attver=235686008);
ALTER TABLE ONLY cdt.receive_notes ALTER COLUMN rn_date SET (pg_attver=235686008);
ALTER TABLE ONLY cdt.receive_notes ALTER COLUMN po_id SET (pg_attver=235686008);
ALTER TABLE ONLY cdt.receive_notes ALTER COLUMN status SET (pg_attver=235686008);
ALTER TABLE ONLY cdt.receive_notes ALTER COLUMN cancel_reason SET (pg_attver=235686008);
ALTER TABLE ONLY cdt.receive_notes ALTER COLUMN notes SET (pg_attver=235686008);
ALTER TABLE ONLY cdt.receive_notes ALTER COLUMN created_at SET (pg_attver=235686008);
ALTER TABLE ONLY cdt.receive_notes ALTER COLUMN updated_at SET (pg_attver=235686008);
ALTER TABLE ONLY cdt.receive_notes ALTER COLUMN created_by SET (pg_attver=235686008);
ALTER TABLE ONLY cdt.receive_notes ALTER COLUMN updated_by SET (pg_attver=235686008);
ALTER TABLE ONLY cdt.receive_notes ALTER COLUMN surat_jalan_vendor SET (pg_attver=436207760);


--
-- Name: receive_notes_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.receive_notes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: receive_notes_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.receive_notes_id_seq OWNED BY cdt.receive_notes.id;


--
-- Name: role_permissions; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.role_permissions (
    role_id bigint NOT NULL,
    module_code character varying(64) NOT NULL,
    can_create boolean DEFAULT false NOT NULL,
    can_read boolean DEFAULT false NOT NULL,
    can_update boolean DEFAULT false NOT NULL,
    can_cancel boolean DEFAULT false NOT NULL,
    can_delete boolean DEFAULT false NOT NULL
);
ALTER TABLE ONLY cdt.role_permissions ALTER COLUMN role_id SET (pg_attver=235115560);
ALTER TABLE ONLY cdt.role_permissions ALTER COLUMN module_code SET (pg_attver=235115560);
ALTER TABLE ONLY cdt.role_permissions ALTER COLUMN can_create SET (pg_attver=235115560);
ALTER TABLE ONLY cdt.role_permissions ALTER COLUMN can_read SET (pg_attver=235115560);
ALTER TABLE ONLY cdt.role_permissions ALTER COLUMN can_update SET (pg_attver=235115560);
ALTER TABLE ONLY cdt.role_permissions ALTER COLUMN can_cancel SET (pg_attver=235115560);
ALTER TABLE ONLY cdt.role_permissions ALTER COLUMN can_delete SET (pg_attver=235115560);


--
-- Name: roles; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.roles (
    id bigint NOT NULL,
    code character varying(50) NOT NULL,
    name character varying(100) NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint,
    updated_by bigint
);
ALTER TABLE ONLY cdt.roles ALTER COLUMN id SET (pg_attver=234981064);
ALTER TABLE ONLY cdt.roles ALTER COLUMN code SET (pg_attver=234981064);
ALTER TABLE ONLY cdt.roles ALTER COLUMN name SET (pg_attver=234981064);
ALTER TABLE ONLY cdt.roles ALTER COLUMN description SET (pg_attver=234981064);
ALTER TABLE ONLY cdt.roles ALTER COLUMN is_active SET (pg_attver=234981064);
ALTER TABLE ONLY cdt.roles ALTER COLUMN created_at SET (pg_attver=234981064);
ALTER TABLE ONLY cdt.roles ALTER COLUMN updated_at SET (pg_attver=234981064);
ALTER TABLE ONLY cdt.roles ALTER COLUMN created_by SET (pg_attver=234981064);
ALTER TABLE ONLY cdt.roles ALTER COLUMN updated_by SET (pg_attver=234981064);


--
-- Name: roles_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.roles_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: roles_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.roles_id_seq OWNED BY cdt.roles.id;


--
-- Name: sales_invoices; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.sales_invoices (
    id bigint NOT NULL,
    invoice_number character varying(32) NOT NULL,
    invoice_date date NOT NULL,
    so_id bigint NOT NULL,
    tax_type character varying(20) NOT NULL,
    gross_amount numeric(15,2) DEFAULT 0 NOT NULL,
    dpp numeric(15,2) DEFAULT 0 NOT NULL,
    ppn_amount numeric(15,2) DEFAULT 0 NOT NULL,
    pph22_amount numeric(15,2) DEFAULT 0 NOT NULL,
    net_amount numeric(15,2) DEFAULT 0 NOT NULL,
    payment_status character varying(32) DEFAULT 'Menunggu SP2D'::character varying NOT NULL,
    paid_at timestamp with time zone,
    notes text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint,
    updated_by bigint,
    ppn_rate numeric(6,2) DEFAULT 11.00 NOT NULL,
    pph22_rate numeric(6,2) DEFAULT 1.50 NOT NULL,
    CONSTRAINT sales_invoices_dpp_check CHECK ((dpp >= (0)::numeric)),
    CONSTRAINT sales_invoices_gross_amount_check CHECK ((gross_amount >= (0)::numeric)),
    CONSTRAINT sales_invoices_net_amount_check CHECK ((net_amount >= (0)::numeric)),
    CONSTRAINT sales_invoices_payment_status_check CHECK (((payment_status)::text = ANY ((ARRAY['Menunggu SP2D'::character varying, 'Cair Lunas'::character varying])::text[]))),
    CONSTRAINT sales_invoices_pph22_amount_check CHECK ((pph22_amount >= (0)::numeric)),
    CONSTRAINT sales_invoices_ppn_amount_check CHECK ((ppn_amount >= (0)::numeric)),
    CONSTRAINT sales_invoices_tax_type_check CHECK (((tax_type)::text = ANY ((ARRAY['WAPU'::character varying, 'NON_WAPU'::character varying])::text[])))
);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN id SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN invoice_number SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN invoice_date SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN so_id SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN tax_type SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN gross_amount SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN dpp SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN ppn_amount SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN pph22_amount SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN net_amount SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN payment_status SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN paid_at SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN notes SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN created_at SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN updated_at SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN created_by SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN updated_by SET (pg_attver=235858232);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN ppn_rate SET (pg_attver=536962288);
ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN pph22_rate SET (pg_attver=536964728);


--
-- Name: sales_invoices_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.sales_invoices_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: sales_invoices_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.sales_invoices_id_seq OWNED BY cdt.sales_invoices.id;


--
-- Name: sales_order_items; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.sales_order_items (
    id bigint NOT NULL,
    so_id bigint NOT NULL,
    product_id bigint NOT NULL,
    qty integer NOT NULL,
    delivered_qty integer DEFAULT 0 NOT NULL,
    unit_price numeric(15,2) NOT NULL,
    subtotal numeric(15,2) NOT NULL,
    CONSTRAINT sales_order_items_check CHECK (((delivered_qty >= 0) AND (delivered_qty <= qty))),
    CONSTRAINT sales_order_items_qty_check CHECK ((qty > 0)),
    CONSTRAINT sales_order_items_subtotal_check CHECK ((subtotal >= (0)::numeric)),
    CONSTRAINT sales_order_items_unit_price_check CHECK ((unit_price >= (0)::numeric))
);
ALTER TABLE ONLY cdt.sales_order_items ALTER COLUMN id SET (pg_attver=235531880);
ALTER TABLE ONLY cdt.sales_order_items ALTER COLUMN so_id SET (pg_attver=235531880);
ALTER TABLE ONLY cdt.sales_order_items ALTER COLUMN product_id SET (pg_attver=235531880);
ALTER TABLE ONLY cdt.sales_order_items ALTER COLUMN qty SET (pg_attver=235531880);
ALTER TABLE ONLY cdt.sales_order_items ALTER COLUMN delivered_qty SET (pg_attver=235531880);
ALTER TABLE ONLY cdt.sales_order_items ALTER COLUMN unit_price SET (pg_attver=235531880);
ALTER TABLE ONLY cdt.sales_order_items ALTER COLUMN subtotal SET (pg_attver=235531880);


--
-- Name: sales_order_items_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.sales_order_items_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: sales_order_items_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.sales_order_items_id_seq OWNED BY cdt.sales_order_items.id;


--
-- Name: sales_orders; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.sales_orders (
    id bigint NOT NULL,
    so_number character varying(32) NOT NULL,
    so_date date NOT NULL,
    customer_id bigint NOT NULL,
    delivery_status character varying(32) DEFAULT 'Open'::character varying NOT NULL,
    gross_total numeric(15,2) DEFAULT 0 NOT NULL,
    status character varying(32) DEFAULT 'Active'::character varying NOT NULL,
    cancel_reason text DEFAULT ''::text NOT NULL,
    notes text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint,
    updated_by bigint,
    CONSTRAINT sales_orders_delivery_status_check CHECK (((delivery_status)::text = ANY ((ARRAY['Open'::character varying, 'Partial Delivered'::character varying, 'Delivered'::character varying])::text[]))),
    CONSTRAINT sales_orders_status_check CHECK (((status)::text = ANY ((ARRAY['Active'::character varying, 'Cancelled'::character varying])::text[])))
);
ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN id SET (pg_attver=235479456);
ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN so_number SET (pg_attver=235479456);
ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN so_date SET (pg_attver=235479456);
ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN customer_id SET (pg_attver=235479456);
ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN delivery_status SET (pg_attver=235479456);
ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN gross_total SET (pg_attver=235479456);
ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN status SET (pg_attver=235479456);
ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN cancel_reason SET (pg_attver=235479456);
ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN notes SET (pg_attver=235479456);
ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN created_at SET (pg_attver=235479456);
ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN updated_at SET (pg_attver=235479456);
ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN created_by SET (pg_attver=235479456);
ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN updated_by SET (pg_attver=235479456);


--
-- Name: sales_orders_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.sales_orders_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: sales_orders_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.sales_orders_id_seq OWNED BY cdt.sales_orders.id;


--
-- Name: schema_migrations; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.schema_migrations (
    version character varying(255) NOT NULL,
    applied_at timestamp with time zone DEFAULT now() NOT NULL
);
ALTER TABLE ONLY cdt.schema_migrations ALTER COLUMN version SET (pg_attver=234906488);
ALTER TABLE ONLY cdt.schema_migrations ALTER COLUMN applied_at SET (pg_attver=234906488);


--
-- Name: sessions; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.sessions (
    id bigint NOT NULL,
    token_hash character varying(64) NOT NULL,
    user_id bigint NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);
ALTER TABLE ONLY cdt.sessions ALTER COLUMN id SET (pg_attver=235076016);
ALTER TABLE ONLY cdt.sessions ALTER COLUMN token_hash SET (pg_attver=235076016);
ALTER TABLE ONLY cdt.sessions ALTER COLUMN user_id SET (pg_attver=235076016);
ALTER TABLE ONLY cdt.sessions ALTER COLUMN expires_at SET (pg_attver=235076016);
ALTER TABLE ONLY cdt.sessions ALTER COLUMN created_at SET (pg_attver=235076016);


--
-- Name: sessions_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.sessions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: sessions_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.sessions_id_seq OWNED BY cdt.sessions.id;


--
-- Name: stock_movements; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.stock_movements (
    id bigint NOT NULL,
    product_id bigint NOT NULL,
    ref_type character varying(20) NOT NULL,
    ref_id bigint NOT NULL,
    good_delta integer DEFAULT 0 NOT NULL,
    defective_delta integer DEFAULT 0 NOT NULL,
    reserved_delta integer DEFAULT 0 NOT NULL,
    notes text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint
);
ALTER TABLE ONLY cdt.stock_movements ALTER COLUMN id SET (pg_attver=235438664);
ALTER TABLE ONLY cdt.stock_movements ALTER COLUMN product_id SET (pg_attver=235438664);
ALTER TABLE ONLY cdt.stock_movements ALTER COLUMN ref_type SET (pg_attver=235438664);
ALTER TABLE ONLY cdt.stock_movements ALTER COLUMN ref_id SET (pg_attver=235438664);
ALTER TABLE ONLY cdt.stock_movements ALTER COLUMN good_delta SET (pg_attver=235438664);
ALTER TABLE ONLY cdt.stock_movements ALTER COLUMN defective_delta SET (pg_attver=235438664);
ALTER TABLE ONLY cdt.stock_movements ALTER COLUMN reserved_delta SET (pg_attver=235438664);
ALTER TABLE ONLY cdt.stock_movements ALTER COLUMN notes SET (pg_attver=235438664);
ALTER TABLE ONLY cdt.stock_movements ALTER COLUMN created_at SET (pg_attver=235438664);
ALTER TABLE ONLY cdt.stock_movements ALTER COLUMN created_by SET (pg_attver=235438664);


--
-- Name: stock_movements_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.stock_movements_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: stock_movements_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.stock_movements_id_seq OWNED BY cdt.stock_movements.id;


--
-- Name: tax_settings; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.tax_settings (
    id bigint NOT NULL,
    ppn_rate numeric(6,2) NOT NULL,
    pph22_rate numeric(6,2) NOT NULL,
    effective_date date NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    is_active boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint,
    updated_by bigint,
    CONSTRAINT tax_settings_pph22_rate_check CHECK ((pph22_rate >= (0)::numeric)),
    CONSTRAINT tax_settings_ppn_rate_check CHECK ((ppn_rate >= (0)::numeric))
);
ALTER TABLE ONLY cdt.tax_settings ALTER COLUMN id SET (pg_attver=536907728);
ALTER TABLE ONLY cdt.tax_settings ALTER COLUMN ppn_rate SET (pg_attver=536907728);
ALTER TABLE ONLY cdt.tax_settings ALTER COLUMN pph22_rate SET (pg_attver=536907728);
ALTER TABLE ONLY cdt.tax_settings ALTER COLUMN effective_date SET (pg_attver=536907728);
ALTER TABLE ONLY cdt.tax_settings ALTER COLUMN description SET (pg_attver=536907728);
ALTER TABLE ONLY cdt.tax_settings ALTER COLUMN is_active SET (pg_attver=536907728);
ALTER TABLE ONLY cdt.tax_settings ALTER COLUMN created_at SET (pg_attver=536907728);
ALTER TABLE ONLY cdt.tax_settings ALTER COLUMN updated_at SET (pg_attver=536907728);
ALTER TABLE ONLY cdt.tax_settings ALTER COLUMN created_by SET (pg_attver=536907728);
ALTER TABLE ONLY cdt.tax_settings ALTER COLUMN updated_by SET (pg_attver=536907728);


--
-- Name: tax_settings_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.tax_settings_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: tax_settings_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.tax_settings_id_seq OWNED BY cdt.tax_settings.id;


--
-- Name: user_permission_overrides; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.user_permission_overrides (
    user_id bigint NOT NULL,
    module_code character varying(64) NOT NULL,
    can_create boolean,
    can_read boolean,
    can_update boolean,
    can_cancel boolean,
    can_delete boolean
);
ALTER TABLE ONLY cdt.user_permission_overrides ALTER COLUMN user_id SET (pg_attver=235145408);
ALTER TABLE ONLY cdt.user_permission_overrides ALTER COLUMN module_code SET (pg_attver=235145408);
ALTER TABLE ONLY cdt.user_permission_overrides ALTER COLUMN can_create SET (pg_attver=235145408);
ALTER TABLE ONLY cdt.user_permission_overrides ALTER COLUMN can_read SET (pg_attver=235145408);
ALTER TABLE ONLY cdt.user_permission_overrides ALTER COLUMN can_update SET (pg_attver=235145408);
ALTER TABLE ONLY cdt.user_permission_overrides ALTER COLUMN can_cancel SET (pg_attver=235145408);
ALTER TABLE ONLY cdt.user_permission_overrides ALTER COLUMN can_delete SET (pg_attver=235145408);


--
-- Name: users; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.users (
    id bigint NOT NULL,
    username character varying(64) NOT NULL,
    password_hash text NOT NULL,
    full_name character varying(150) DEFAULT ''::character varying NOT NULL,
    email character varying(150) DEFAULT ''::character varying NOT NULL,
    phone character varying(50) DEFAULT ''::character varying NOT NULL,
    bio_title character varying(150) DEFAULT ''::character varying NOT NULL,
    role_id bigint NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint,
    updated_by bigint
);
ALTER TABLE ONLY cdt.users ALTER COLUMN id SET (pg_attver=235020184);
ALTER TABLE ONLY cdt.users ALTER COLUMN username SET (pg_attver=235020184);
ALTER TABLE ONLY cdt.users ALTER COLUMN password_hash SET (pg_attver=235020184);
ALTER TABLE ONLY cdt.users ALTER COLUMN full_name SET (pg_attver=235020184);
ALTER TABLE ONLY cdt.users ALTER COLUMN email SET (pg_attver=235020184);
ALTER TABLE ONLY cdt.users ALTER COLUMN phone SET (pg_attver=235020184);
ALTER TABLE ONLY cdt.users ALTER COLUMN bio_title SET (pg_attver=235020184);
ALTER TABLE ONLY cdt.users ALTER COLUMN role_id SET (pg_attver=235020184);
ALTER TABLE ONLY cdt.users ALTER COLUMN is_active SET (pg_attver=235020184);
ALTER TABLE ONLY cdt.users ALTER COLUMN created_at SET (pg_attver=235020184);
ALTER TABLE ONLY cdt.users ALTER COLUMN updated_at SET (pg_attver=235020184);
ALTER TABLE ONLY cdt.users ALTER COLUMN created_by SET (pg_attver=235020184);
ALTER TABLE ONLY cdt.users ALTER COLUMN updated_by SET (pg_attver=235020184);


--
-- Name: users_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: users_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.users_id_seq OWNED BY cdt.users.id;


--
-- Name: vendors; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.vendors (
    id bigint NOT NULL,
    vendor_code character varying(32) NOT NULL,
    name character varying(200) NOT NULL,
    address text DEFAULT ''::text NOT NULL,
    pic character varying(150) DEFAULT ''::character varying NOT NULL,
    phone character varying(50) DEFAULT ''::character varying NOT NULL,
    mobile character varying(50) DEFAULT ''::character varying NOT NULL,
    email character varying(150) DEFAULT ''::character varying NOT NULL,
    notes text DEFAULT ''::text NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint,
    updated_by bigint
);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN id SET (pg_attver=235236688);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN vendor_code SET (pg_attver=235236688);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN name SET (pg_attver=235236688);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN address SET (pg_attver=235236688);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN pic SET (pg_attver=235236688);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN phone SET (pg_attver=235236688);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN mobile SET (pg_attver=235236688);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN email SET (pg_attver=235236688);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN notes SET (pg_attver=235236688);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN is_active SET (pg_attver=235236688);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN created_at SET (pg_attver=235236688);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN updated_at SET (pg_attver=235236688);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN created_by SET (pg_attver=235236688);
ALTER TABLE ONLY cdt.vendors ALTER COLUMN updated_by SET (pg_attver=235236688);


--
-- Name: vendors_id_seq; Type: SEQUENCE; Schema: cdt; Owner: -
--

CREATE SEQUENCE cdt.vendors_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: vendors_id_seq; Type: SEQUENCE OWNED BY; Schema: cdt; Owner: -
--

ALTER SEQUENCE cdt.vendors_id_seq OWNED BY cdt.vendors.id;


--
-- Name: warehouse_stocks; Type: TABLE; Schema: cdt; Owner: -
--

CREATE TABLE cdt.warehouse_stocks (
    product_id bigint NOT NULL,
    good_qty integer DEFAULT 0 NOT NULL,
    defective_qty integer DEFAULT 0 NOT NULL,
    reserved_qty integer DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT chk_reserved_lte_good CHECK ((reserved_qty <= good_qty)),
    CONSTRAINT warehouse_stocks_defective_qty_check CHECK ((defective_qty >= 0)),
    CONSTRAINT warehouse_stocks_good_qty_check CHECK ((good_qty >= 0)),
    CONSTRAINT warehouse_stocks_reserved_qty_check CHECK ((reserved_qty >= 0))
);
ALTER TABLE ONLY cdt.warehouse_stocks ALTER COLUMN product_id SET (pg_attver=235400608);
ALTER TABLE ONLY cdt.warehouse_stocks ALTER COLUMN good_qty SET (pg_attver=235400608);
ALTER TABLE ONLY cdt.warehouse_stocks ALTER COLUMN defective_qty SET (pg_attver=235400608);
ALTER TABLE ONLY cdt.warehouse_stocks ALTER COLUMN reserved_qty SET (pg_attver=235400608);
ALTER TABLE ONLY cdt.warehouse_stocks ALTER COLUMN updated_at SET (pg_attver=235400608);


--
-- Name: companies id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.companies ALTER COLUMN id SET DEFAULT nextval('cdt.companies_id_seq'::regclass);


--
-- Name: customers id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.customers ALTER COLUMN id SET DEFAULT nextval('cdt.customers_id_seq'::regclass);


--
-- Name: delivery_note_items id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.delivery_note_items ALTER COLUMN id SET DEFAULT nextval('cdt.delivery_note_items_id_seq'::regclass);


--
-- Name: delivery_notes id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.delivery_notes ALTER COLUMN id SET DEFAULT nextval('cdt.delivery_notes_id_seq'::regclass);


--
-- Name: product_prices id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.product_prices ALTER COLUMN id SET DEFAULT nextval('cdt.product_prices_id_seq'::regclass);


--
-- Name: products id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.products ALTER COLUMN id SET DEFAULT nextval('cdt.products_id_seq'::regclass);


--
-- Name: purchase_order_items id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.purchase_order_items ALTER COLUMN id SET DEFAULT nextval('cdt.purchase_order_items_id_seq'::regclass);


--
-- Name: purchase_orders id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.purchase_orders ALTER COLUMN id SET DEFAULT nextval('cdt.purchase_orders_id_seq'::regclass);


--
-- Name: receive_note_items id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.receive_note_items ALTER COLUMN id SET DEFAULT nextval('cdt.receive_note_items_id_seq'::regclass);


--
-- Name: receive_notes id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.receive_notes ALTER COLUMN id SET DEFAULT nextval('cdt.receive_notes_id_seq'::regclass);


--
-- Name: roles id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.roles ALTER COLUMN id SET DEFAULT nextval('cdt.roles_id_seq'::regclass);


--
-- Name: sales_invoices id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_invoices ALTER COLUMN id SET DEFAULT nextval('cdt.sales_invoices_id_seq'::regclass);


--
-- Name: sales_order_items id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_order_items ALTER COLUMN id SET DEFAULT nextval('cdt.sales_order_items_id_seq'::regclass);


--
-- Name: sales_orders id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_orders ALTER COLUMN id SET DEFAULT nextval('cdt.sales_orders_id_seq'::regclass);


--
-- Name: sessions id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sessions ALTER COLUMN id SET DEFAULT nextval('cdt.sessions_id_seq'::regclass);


--
-- Name: stock_movements id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.stock_movements ALTER COLUMN id SET DEFAULT nextval('cdt.stock_movements_id_seq'::regclass);


--
-- Name: tax_settings id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.tax_settings ALTER COLUMN id SET DEFAULT nextval('cdt.tax_settings_id_seq'::regclass);


--
-- Name: users id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.users ALTER COLUMN id SET DEFAULT nextval('cdt.users_id_seq'::regclass);


--
-- Name: vendors id; Type: DEFAULT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.vendors ALTER COLUMN id SET DEFAULT nextval('cdt.vendors_id_seq'::regclass);


--
-- Name: companies companies_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.companies
    ADD CONSTRAINT companies_pkey PRIMARY KEY (id);


--
-- Name: customers customers_customer_code_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.customers
    ADD CONSTRAINT customers_customer_code_key UNIQUE (customer_code);


--
-- Name: customers customers_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.customers
    ADD CONSTRAINT customers_pkey PRIMARY KEY (id);


--
-- Name: delivery_note_items delivery_note_items_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.delivery_note_items
    ADD CONSTRAINT delivery_note_items_pkey PRIMARY KEY (id);


--
-- Name: delivery_notes delivery_notes_dn_number_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.delivery_notes
    ADD CONSTRAINT delivery_notes_dn_number_key UNIQUE (dn_number);


--
-- Name: delivery_notes delivery_notes_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.delivery_notes
    ADD CONSTRAINT delivery_notes_pkey PRIMARY KEY (id);


--
-- Name: document_sequences document_sequences_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.document_sequences
    ADD CONSTRAINT document_sequences_pkey PRIMARY KEY (prefix, period_key);


--
-- Name: modules modules_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.modules
    ADD CONSTRAINT modules_pkey PRIMARY KEY (code);


--
-- Name: product_prices product_prices_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.product_prices
    ADD CONSTRAINT product_prices_pkey PRIMARY KEY (id);


--
-- Name: product_prices product_prices_product_id_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.product_prices
    ADD CONSTRAINT product_prices_product_id_key UNIQUE (product_id);


--
-- Name: products products_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.products
    ADD CONSTRAINT products_pkey PRIMARY KEY (id);


--
-- Name: products products_product_code_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.products
    ADD CONSTRAINT products_product_code_key UNIQUE (product_code);


--
-- Name: purchase_order_items purchase_order_items_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.purchase_order_items
    ADD CONSTRAINT purchase_order_items_pkey PRIMARY KEY (id);


--
-- Name: purchase_order_items purchase_order_items_po_id_product_id_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.purchase_order_items
    ADD CONSTRAINT purchase_order_items_po_id_product_id_key UNIQUE (po_id, product_id);


--
-- Name: purchase_orders purchase_orders_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.purchase_orders
    ADD CONSTRAINT purchase_orders_pkey PRIMARY KEY (id);


--
-- Name: purchase_orders purchase_orders_po_number_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.purchase_orders
    ADD CONSTRAINT purchase_orders_po_number_key UNIQUE (po_number);


--
-- Name: receive_note_items receive_note_items_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.receive_note_items
    ADD CONSTRAINT receive_note_items_pkey PRIMARY KEY (id);


--
-- Name: receive_notes receive_notes_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.receive_notes
    ADD CONSTRAINT receive_notes_pkey PRIMARY KEY (id);


--
-- Name: receive_notes receive_notes_rn_number_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.receive_notes
    ADD CONSTRAINT receive_notes_rn_number_key UNIQUE (rn_number);


--
-- Name: role_permissions role_permissions_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.role_permissions
    ADD CONSTRAINT role_permissions_pkey PRIMARY KEY (role_id, module_code);


--
-- Name: roles roles_code_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.roles
    ADD CONSTRAINT roles_code_key UNIQUE (code);


--
-- Name: roles roles_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (id);


--
-- Name: sales_invoices sales_invoices_invoice_number_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_invoices
    ADD CONSTRAINT sales_invoices_invoice_number_key UNIQUE (invoice_number);


--
-- Name: sales_invoices sales_invoices_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_invoices
    ADD CONSTRAINT sales_invoices_pkey PRIMARY KEY (id);


--
-- Name: sales_invoices sales_invoices_so_id_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_invoices
    ADD CONSTRAINT sales_invoices_so_id_key UNIQUE (so_id);


--
-- Name: sales_order_items sales_order_items_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_order_items
    ADD CONSTRAINT sales_order_items_pkey PRIMARY KEY (id);


--
-- Name: sales_order_items sales_order_items_so_id_product_id_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_order_items
    ADD CONSTRAINT sales_order_items_so_id_product_id_key UNIQUE (so_id, product_id);


--
-- Name: sales_orders sales_orders_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_orders
    ADD CONSTRAINT sales_orders_pkey PRIMARY KEY (id);


--
-- Name: sales_orders sales_orders_so_number_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_orders
    ADD CONSTRAINT sales_orders_so_number_key UNIQUE (so_number);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: sessions sessions_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sessions
    ADD CONSTRAINT sessions_pkey PRIMARY KEY (id);


--
-- Name: sessions sessions_token_hash_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sessions
    ADD CONSTRAINT sessions_token_hash_key UNIQUE (token_hash);


--
-- Name: stock_movements stock_movements_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.stock_movements
    ADD CONSTRAINT stock_movements_pkey PRIMARY KEY (id);


--
-- Name: tax_settings tax_settings_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.tax_settings
    ADD CONSTRAINT tax_settings_pkey PRIMARY KEY (id);


--
-- Name: user_permission_overrides user_permission_overrides_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.user_permission_overrides
    ADD CONSTRAINT user_permission_overrides_pkey PRIMARY KEY (user_id, module_code);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: users users_username_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.users
    ADD CONSTRAINT users_username_key UNIQUE (username);


--
-- Name: vendors vendors_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.vendors
    ADD CONSTRAINT vendors_pkey PRIMARY KEY (id);


--
-- Name: vendors vendors_vendor_code_key; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.vendors
    ADD CONSTRAINT vendors_vendor_code_key UNIQUE (vendor_code);


--
-- Name: warehouse_stocks warehouse_stocks_pkey; Type: CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.warehouse_stocks
    ADD CONSTRAINT warehouse_stocks_pkey PRIMARY KEY (product_id);


--
-- Name: idx_delivery_note_items_dn; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_delivery_note_items_dn ON cdt.delivery_note_items USING btree (dn_id);


--
-- Name: idx_delivery_notes_status_so; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_delivery_notes_status_so ON cdt.delivery_notes USING btree (so_id, status);


--
-- Name: idx_purchase_order_items_po_id; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_purchase_order_items_po_id ON cdt.purchase_order_items USING btree (po_id);


--
-- Name: idx_purchase_orders_status; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_purchase_orders_status ON cdt.purchase_orders USING btree (approval_status, receipt_status);


--
-- Name: idx_receive_note_items_rn_id; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_receive_note_items_rn_id ON cdt.receive_note_items USING btree (rn_id);


--
-- Name: idx_receive_notes_po_id_status; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_receive_notes_po_id_status ON cdt.receive_notes USING btree (po_id, status);


--
-- Name: idx_sales_invoices_invoice_date; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_sales_invoices_invoice_date ON cdt.sales_invoices USING btree (invoice_date);


--
-- Name: idx_sales_invoices_payment_status; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_sales_invoices_payment_status ON cdt.sales_invoices USING btree (payment_status);


--
-- Name: idx_sales_invoices_so; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_sales_invoices_so ON cdt.sales_invoices USING btree (so_id);


--
-- Name: idx_sales_order_items_so_product; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_sales_order_items_so_product ON cdt.sales_order_items USING btree (so_id, product_id);


--
-- Name: idx_sales_orders_status_delivery; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_sales_orders_status_delivery ON cdt.sales_orders USING btree (status, delivery_status);


--
-- Name: idx_sessions_expires_at; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_sessions_expires_at ON cdt.sessions USING btree (expires_at);


--
-- Name: idx_sessions_user_id; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_sessions_user_id ON cdt.sessions USING btree (user_id);


--
-- Name: idx_stock_movements_product_created; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_stock_movements_product_created ON cdt.stock_movements USING btree (product_id, created_at DESC);


--
-- Name: idx_stock_movements_product_id; Type: INDEX; Schema: cdt; Owner: -
--

CREATE INDEX idx_stock_movements_product_id ON cdt.stock_movements USING btree (product_id);


--
-- Name: uq_tax_settings_one_active; Type: INDEX; Schema: cdt; Owner: -
--

CREATE UNIQUE INDEX uq_tax_settings_one_active ON cdt.tax_settings USING btree (is_active) WHERE (is_active = true);


--
-- Name: delivery_note_items delivery_note_items_dn_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.delivery_note_items
    ADD CONSTRAINT delivery_note_items_dn_id_fkey FOREIGN KEY (dn_id) REFERENCES cdt.delivery_notes(id) ON DELETE CASCADE;


--
-- Name: delivery_note_items delivery_note_items_product_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.delivery_note_items
    ADD CONSTRAINT delivery_note_items_product_id_fkey FOREIGN KEY (product_id) REFERENCES cdt.products(id);


--
-- Name: delivery_note_items delivery_note_items_so_item_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.delivery_note_items
    ADD CONSTRAINT delivery_note_items_so_item_id_fkey FOREIGN KEY (so_item_id) REFERENCES cdt.sales_order_items(id);


--
-- Name: delivery_notes delivery_notes_so_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.delivery_notes
    ADD CONSTRAINT delivery_notes_so_id_fkey FOREIGN KEY (so_id) REFERENCES cdt.sales_orders(id);


--
-- Name: product_prices product_prices_product_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.product_prices
    ADD CONSTRAINT product_prices_product_id_fkey FOREIGN KEY (product_id) REFERENCES cdt.products(id) ON DELETE CASCADE;


--
-- Name: products products_vendor_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.products
    ADD CONSTRAINT products_vendor_id_fkey FOREIGN KEY (vendor_id) REFERENCES cdt.vendors(id);


--
-- Name: purchase_order_items purchase_order_items_po_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.purchase_order_items
    ADD CONSTRAINT purchase_order_items_po_id_fkey FOREIGN KEY (po_id) REFERENCES cdt.purchase_orders(id) ON DELETE CASCADE;


--
-- Name: purchase_order_items purchase_order_items_product_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.purchase_order_items
    ADD CONSTRAINT purchase_order_items_product_id_fkey FOREIGN KEY (product_id) REFERENCES cdt.products(id);


--
-- Name: purchase_orders purchase_orders_so_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.purchase_orders
    ADD CONSTRAINT purchase_orders_so_id_fkey FOREIGN KEY (so_id) REFERENCES cdt.sales_orders(id);


--
-- Name: purchase_orders purchase_orders_vendor_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.purchase_orders
    ADD CONSTRAINT purchase_orders_vendor_id_fkey FOREIGN KEY (vendor_id) REFERENCES cdt.vendors(id);


--
-- Name: receive_note_items receive_note_items_po_item_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.receive_note_items
    ADD CONSTRAINT receive_note_items_po_item_id_fkey FOREIGN KEY (po_item_id) REFERENCES cdt.purchase_order_items(id);


--
-- Name: receive_note_items receive_note_items_product_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.receive_note_items
    ADD CONSTRAINT receive_note_items_product_id_fkey FOREIGN KEY (product_id) REFERENCES cdt.products(id);


--
-- Name: receive_note_items receive_note_items_rn_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.receive_note_items
    ADD CONSTRAINT receive_note_items_rn_id_fkey FOREIGN KEY (rn_id) REFERENCES cdt.receive_notes(id) ON DELETE CASCADE;


--
-- Name: receive_notes receive_notes_po_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.receive_notes
    ADD CONSTRAINT receive_notes_po_id_fkey FOREIGN KEY (po_id) REFERENCES cdt.purchase_orders(id);


--
-- Name: role_permissions role_permissions_module_code_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.role_permissions
    ADD CONSTRAINT role_permissions_module_code_fkey FOREIGN KEY (module_code) REFERENCES cdt.modules(code) ON DELETE CASCADE;


--
-- Name: role_permissions role_permissions_role_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.role_permissions
    ADD CONSTRAINT role_permissions_role_id_fkey FOREIGN KEY (role_id) REFERENCES cdt.roles(id) ON DELETE CASCADE;


--
-- Name: sales_invoices sales_invoices_so_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_invoices
    ADD CONSTRAINT sales_invoices_so_id_fkey FOREIGN KEY (so_id) REFERENCES cdt.sales_orders(id);


--
-- Name: sales_order_items sales_order_items_product_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_order_items
    ADD CONSTRAINT sales_order_items_product_id_fkey FOREIGN KEY (product_id) REFERENCES cdt.products(id);


--
-- Name: sales_order_items sales_order_items_so_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_order_items
    ADD CONSTRAINT sales_order_items_so_id_fkey FOREIGN KEY (so_id) REFERENCES cdt.sales_orders(id) ON DELETE CASCADE;


--
-- Name: sales_orders sales_orders_customer_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sales_orders
    ADD CONSTRAINT sales_orders_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES cdt.customers(id);


--
-- Name: sessions sessions_user_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.sessions
    ADD CONSTRAINT sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES cdt.users(id) ON DELETE CASCADE;


--
-- Name: stock_movements stock_movements_product_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.stock_movements
    ADD CONSTRAINT stock_movements_product_id_fkey FOREIGN KEY (product_id) REFERENCES cdt.products(id);


--
-- Name: user_permission_overrides user_permission_overrides_module_code_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.user_permission_overrides
    ADD CONSTRAINT user_permission_overrides_module_code_fkey FOREIGN KEY (module_code) REFERENCES cdt.modules(code) ON DELETE CASCADE;


--
-- Name: user_permission_overrides user_permission_overrides_user_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.user_permission_overrides
    ADD CONSTRAINT user_permission_overrides_user_id_fkey FOREIGN KEY (user_id) REFERENCES cdt.users(id) ON DELETE CASCADE;


--
-- Name: users users_role_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.users
    ADD CONSTRAINT users_role_id_fkey FOREIGN KEY (role_id) REFERENCES cdt.roles(id);


--
-- Name: warehouse_stocks warehouse_stocks_product_id_fkey; Type: FK CONSTRAINT; Schema: cdt; Owner: -
--

ALTER TABLE ONLY cdt.warehouse_stocks
    ADD CONSTRAINT warehouse_stocks_product_id_fkey FOREIGN KEY (product_id) REFERENCES cdt.products(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict ituiEPEu4nh2azbC48WH7gokzucR1wNm8TNqOkiIUhDAz5a2k5epVdaIcn22leS

--
-- PostgreSQL database dump
--

\restrict Gi2Q8fP6jADIjRbAArQxGqvx0kZFy5PUd8cnh7gjieEwHEF13VUny8Da43F5old

-- Dumped from database version 17.12
-- Dumped by pg_dump version 18.6 (Ubuntu 18.6-0ubuntu0.26.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Data for Name: modules; Type: TABLE DATA; Schema: cdt; Owner: -
--

INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('dashboard_penjualan', 'Dashboard Penjualan', 'Dashboard', 10);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('sales_order', 'Sales Order', 'Sales', 20);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('sales_return', 'Sales Return', 'Sales', 21);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('sales_invoice', 'Sales Invoice', 'Sales', 22);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('purchase_order', 'Purchase Order', 'Purchasing', 30);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('purchase_return', 'Purchase Return', 'Purchasing', 31);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('receive_note', 'Penerimaan (Receive Note)', 'Warehouse', 40);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('delivery_note', 'Pengiriman (Delivery Note)', 'Warehouse', 41);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('warehouse_stock', 'Stock Gudang', 'Warehouse', 42);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('master_product', 'Master Produk', 'Master Data', 50);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('master_price', 'Master Harga', 'Master Data', 51);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('master_customer', 'Master Customer', 'Master Data', 52);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('master_vendor', 'Master Vendor', 'Master Data', 53);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('master_company', 'Master Perusahaan', 'Master Data', 54);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('master_user', 'Master User (ACL)', 'Administration', 60);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('master_tax', 'Master Pajak', 'Master Data', 55);
INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES ('master_role', 'Master Role', 'Administration', 75);


--
-- PostgreSQL database dump complete
--

\unrestrict Gi2Q8fP6jADIjRbAArQxGqvx0kZFy5PUd8cnh7gjieEwHEF13VUny8Da43F5old

--
-- PostgreSQL database dump
--

\restrict MuFJxkhHDcearHU2AUwKeM8t6WebjDuz3YykpYjSzGferkriVFAeMJS89zh2ORZ

-- Dumped from database version 17.12
-- Dumped by pg_dump version 18.6 (Ubuntu 18.6-0ubuntu0.26.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Data for Name: roles; Type: TABLE DATA; Schema: cdt; Owner: -
--

INSERT INTO cdt.roles (id, code, name, description, is_active, created_at, updated_at, created_by, updated_by) VALUES (1, 'SUPERADMIN', 'Super Administrator', 'Full access to all modules including Master User (ACL)', true, '2026-11-29 06:50:18.724595+00', '2026-11-29 06:50:18.724595+00', NULL, NULL);
INSERT INTO cdt.roles (id, code, name, description, is_active, created_at, updated_at, created_by, updated_by) VALUES (2, 'ADMIN', 'Administrator', 'Operational administration across modules', true, '2026-11-29 06:50:18.724595+00', '2026-11-29 06:50:18.724595+00', NULL, NULL);
INSERT INTO cdt.roles (id, code, name, description, is_active, created_at, updated_at, created_by, updated_by) VALUES (3, 'SALES', 'Sales Staff', 'Manage Sales Orders, Sales Invoices, and Customer data', true, '2026-11-29 06:50:18.724595+00', '2026-11-29 06:50:18.724595+00', NULL, NULL);
INSERT INTO cdt.roles (id, code, name, description, is_active, created_at, updated_at, created_by, updated_by) VALUES (4, 'PURCHASING', 'Purchasing Staff', 'Manage Purchase Orders and Vendor/Product data', true, '2026-11-29 06:50:18.724595+00', '2026-11-29 06:50:18.724595+00', NULL, NULL);
INSERT INTO cdt.roles (id, code, name, description, is_active, created_at, updated_at, created_by, updated_by) VALUES (5, 'WAREHOUSE', 'Warehouse Staff', 'Manage Receive Notes, Delivery Notes, and Warehouse Stock', true, '2026-11-29 06:50:18.724595+00', '2026-11-29 06:50:18.724595+00', NULL, NULL);
INSERT INTO cdt.roles (id, code, name, description, is_active, created_at, updated_at, created_by, updated_by) VALUES (6, 'DIREKTUR', 'Direktur', 'Akses baca seluruh modul; izin perubahan dikelola SUPERADMIN', true, '2026-12-01 15:19:24.838615+00', '2026-12-01 15:19:24.838615+00', NULL, NULL);
INSERT INTO cdt.roles (id, code, name, description, is_active, created_at, updated_at, created_by, updated_by) VALUES (7, 'MANAGER', 'Manager', 'Akses baca seluruh modul; izin perubahan dikelola SUPERADMIN', true, '2026-12-01 15:19:24.838615+00', '2026-12-01 15:19:24.838615+00', NULL, NULL);


--
-- Name: roles_id_seq; Type: SEQUENCE SET; Schema: cdt; Owner: -
--

SELECT pg_catalog.setval('cdt.roles_id_seq', 9, true);


--
-- PostgreSQL database dump complete
--

\unrestrict MuFJxkhHDcearHU2AUwKeM8t6WebjDuz3YykpYjSzGferkriVFAeMJS89zh2ORZ

--
-- PostgreSQL database dump
--

\restrict rchNZAKi0uS73SFrE3rKjqxAiNRZKX8zRolEBEU6w2J3Jo6dhMDhYngtREEkveX

-- Dumped from database version 17.12
-- Dumped by pg_dump version 18.6 (Ubuntu 18.6-0ubuntu0.26.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Data for Name: role_permissions; Type: TABLE DATA; Schema: cdt; Owner: -
--

INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'sales_order', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'sales_return', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'sales_invoice', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'purchase_order', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'purchase_return', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'receive_note', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'delivery_note', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'master_price', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'master_customer', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'master_vendor', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'dashboard_penjualan', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'warehouse_stock', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'master_product', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'master_tax', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'master_company', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'master_user', true, true, true, true, true);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'dashboard_penjualan', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'dashboard_penjualan', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'sales_order', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'sales_order', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'sales_return', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'sales_return', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'sales_invoice', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'sales_invoice', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'purchase_order', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'purchase_order', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'purchase_return', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'purchase_return', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'receive_note', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'receive_note', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'delivery_note', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'delivery_note', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'warehouse_stock', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'warehouse_stock', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'master_product', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'master_product', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'master_price', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'master_price', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'master_customer', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'master_customer', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'master_vendor', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'master_vendor', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'master_company', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'master_company', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'master_user', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'master_user', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (6, 'master_tax', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (7, 'master_tax', false, true, false, false, false);
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete) VALUES (1, 'master_role', true, true, true, true, true);


--
-- PostgreSQL database dump complete
--

\unrestrict rchNZAKi0uS73SFrE3rKjqxAiNRZKX8zRolEBEU6w2J3Jo6dhMDhYngtREEkveX

--
-- PostgreSQL database dump
--

\restrict gdW4yk6QDR4zCm8gz42xhnXEuxeJfZdFosGvwV6ymYuND8Ru1OJ0hLwq515aCZf

-- Dumped from database version 17.12
-- Dumped by pg_dump version 18.6 (Ubuntu 18.6-0ubuntu0.26.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Data for Name: companies; Type: TABLE DATA; Schema: cdt; Owner: -
--

INSERT INTO cdt.companies (id, name, address, phone, email, npwp, director_name, director_title, bank_name, bank_account_no, bank_account_name, legal_notes, created_at, updated_at, created_by, updated_by, logo_path) VALUES (2, 'Perusahaan Demo E2E', 'Jl. Contoh No. 3, Jakarta', '021-000002', 'company@example.invalid', '', 'Direktur Demo', 'Direktur', '', '', '', 'E2E-DUMMY: sistem-pengadaan-go/v1/company', '2026-11-29 10:53:24.686035+00', '2026-11-29 18:26:19.752346+00', NULL, 1, '');


--
-- Name: companies_id_seq; Type: SEQUENCE SET; Schema: cdt; Owner: -
--

SELECT pg_catalog.setval('cdt.companies_id_seq', 2, true);


--
-- PostgreSQL database dump complete
--

\unrestrict gdW4yk6QDR4zCm8gz42xhnXEuxeJfZdFosGvwV6ymYuND8Ru1OJ0hLwq515aCZf

--
-- PostgreSQL database dump
--

\restrict pc9mpiIefHbUAMgQOVgKVWbp46AhPqgMxJNMcOzxAUj6K43bosKie1ykR6n2Lwx

-- Dumped from database version 17.12
-- Dumped by pg_dump version 18.6 (Ubuntu 18.6-0ubuntu0.26.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Data for Name: vendors; Type: TABLE DATA; Schema: cdt; Owner: -
--

INSERT INTO cdt.vendors (id, vendor_code, name, address, pic, phone, mobile, email, notes, is_active, created_at, updated_at, created_by, updated_by) VALUES (2, 'VND20260002', 'Vendor Demo E2E', 'Jl. Contoh No. 1, Jakarta', 'Tim Demo', '021-000000', '080000000000', 'vendor@example.invalid', 'E2E-DUMMY: sistem-pengadaan-go/v1/vendor', true, '2026-11-29 10:53:24.686035+00', '2026-11-29 10:53:39.042963+00', NULL, NULL);


--
-- Name: vendors_id_seq; Type: SEQUENCE SET; Schema: cdt; Owner: -
--

SELECT pg_catalog.setval('cdt.vendors_id_seq', 2, true);


--
-- PostgreSQL database dump complete
--

\unrestrict pc9mpiIefHbUAMgQOVgKVWbp46AhPqgMxJNMcOzxAUj6K43bosKie1ykR6n2Lwx

--
-- PostgreSQL database dump
--

\restrict ym5q8HtuZV1gJszFWtlJawVKhSkNauzfjGZqIm6Uo1A6YQNMQVaJapFbvNdQ7l6

-- Dumped from database version 17.12
-- Dumped by pg_dump version 18.6 (Ubuntu 18.6-0ubuntu0.26.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Data for Name: customers; Type: TABLE DATA; Schema: cdt; Owner: -
--

INSERT INTO cdt.customers (id, customer_code, name, address, pic, phone, mobile, email, notes, is_active, created_at, updated_at, created_by, updated_by) VALUES (2, 'CUS20260002', 'Customer Demo E2E', 'Jl. Contoh No. 2, Jakarta', 'Tim Demo', '021-000001', '080000000001', 'customer@example.invalid', 'E2E-DUMMY: sistem-pengadaan-go/v1/customer', true, '2026-11-29 10:53:24.686035+00', '2026-11-29 10:53:39.042963+00', NULL, NULL);


--
-- Name: customers_id_seq; Type: SEQUENCE SET; Schema: cdt; Owner: -
--

SELECT pg_catalog.setval('cdt.customers_id_seq', 2, true);


--
-- PostgreSQL database dump complete
--

\unrestrict ym5q8HtuZV1gJszFWtlJawVKhSkNauzfjGZqIm6Uo1A6YQNMQVaJapFbvNdQ7l6

--
-- PostgreSQL database dump
--

\restrict Fm7viXwCvHT9yoJw7DhdHpddARCaDfBMLgIP0bdJy6WL4VJRbhaAiuc4JSKrOh9

-- Dumped from database version 17.12
-- Dumped by pg_dump version 18.6 (Ubuntu 18.6-0ubuntu0.26.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Data for Name: products; Type: TABLE DATA; Schema: cdt; Owner: -
--

INSERT INTO cdt.products (id, product_code, name, vendor_id, category, unit, is_active, created_at, updated_at, created_by, updated_by) VALUES (2, 'PRD20260002', 'Produk Uji E2E', 2, 'E2E-DUMMY: sistem-pengadaan-go/v1/product', 'unit', true, '2026-11-29 10:53:24.686035+00', '2026-11-29 10:53:39.042963+00', NULL, NULL);
INSERT INTO cdt.products (id, product_code, name, vendor_id, category, unit, is_active, created_at, updated_at, created_by, updated_by) VALUES (3, 'PRD20260003', 'Thinkpad X1 Carbon', 2, 'Notebook', 'pcs', true, '2026-11-29 16:25:22.860605+00', '2026-11-29 16:25:22.860605+00', 1, 1);


--
-- Name: products_id_seq; Type: SEQUENCE SET; Schema: cdt; Owner: -
--

SELECT pg_catalog.setval('cdt.products_id_seq', 3, true);


--
-- PostgreSQL database dump complete
--

\unrestrict Fm7viXwCvHT9yoJw7DhdHpddARCaDfBMLgIP0bdJy6WL4VJRbhaAiuc4JSKrOh9

--
-- PostgreSQL database dump
--

\restrict BNIImFdOemiJyeRV8reWsZtdO88VxFswjJ6lt8yTlDSZfqNZx7F682FXVg0yhfQ

-- Dumped from database version 17.12
-- Dumped by pg_dump version 18.6 (Ubuntu 18.6-0ubuntu0.26.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Data for Name: product_prices; Type: TABLE DATA; Schema: cdt; Owner: -
--

INSERT INTO cdt.product_prices (id, product_id, buy_price, margin_percent, sell_price, created_at, updated_at, created_by, updated_by) VALUES (3, 2, 100000.00, 20.00, 120000.00, '2026-11-29 10:53:24.686035+00', '2026-11-29 10:53:24.686035+00', NULL, NULL);
INSERT INTO cdt.product_prices (id, product_id, buy_price, margin_percent, sell_price, created_at, updated_at, created_by, updated_by) VALUES (5, 3, 15500000.00, 7.00, 16585000.00, '2026-11-29 16:25:54.106098+00', '2026-11-29 16:25:54.106098+00', 1, 1);


--
-- Name: product_prices_id_seq; Type: SEQUENCE SET; Schema: cdt; Owner: -
--

SELECT pg_catalog.setval('cdt.product_prices_id_seq', 5, true);


--
-- PostgreSQL database dump complete
--

\unrestrict BNIImFdOemiJyeRV8reWsZtdO88VxFswjJ6lt8yTlDSZfqNZx7F682FXVg0yhfQ

--
-- PostgreSQL database dump
--

\restrict R4YbSwKl1XDtvVP7RGtVtnR0thUuye2X5511E255lke1GJrB3uZcP3pBfzjdV4y

-- Dumped from database version 17.12
-- Dumped by pg_dump version 18.6 (Ubuntu 18.6-0ubuntu0.26.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Data for Name: tax_settings; Type: TABLE DATA; Schema: cdt; Owner: -
--

INSERT INTO cdt.tax_settings (id, ppn_rate, pph22_rate, effective_date, description, is_active, created_at, updated_at, created_by, updated_by) VALUES (1, 11.00, 1.50, '2026-11-29', 'Tarif PPN 11% & PPh 22 1.5%', true, '2026-11-29 09:37:30.868572+00', '2026-11-29 09:37:30.868572+00', NULL, NULL);


--
-- Name: tax_settings_id_seq; Type: SEQUENCE SET; Schema: cdt; Owner: -
--

SELECT pg_catalog.setval('cdt.tax_settings_id_seq', 1, true);


--
-- PostgreSQL database dump complete
--

\unrestrict R4YbSwKl1XDtvVP7RGtVtnR0thUuye2X5511E255lke1GJrB3uZcP3pBfzjdV4y


-- Do not retain source user IDs or server-local logo paths in the target database.
UPDATE cdt.companies SET created_by = NULL, updated_by = NULL;
UPDATE cdt.vendors SET created_by = NULL, updated_by = NULL;
UPDATE cdt.customers SET created_by = NULL, updated_by = NULL;
UPDATE cdt.products SET created_by = NULL, updated_by = NULL;
UPDATE cdt.product_prices SET created_by = NULL, updated_by = NULL;
UPDATE cdt.roles SET created_by = NULL, updated_by = NULL;
UPDATE cdt.tax_settings SET created_by = NULL, updated_by = NULL;
UPDATE cdt.companies SET logo_path = '';

SELECT pg_catalog.setval('cdt.roles_id_seq', COALESCE(MAX(id), 1), COUNT(*) > 0) FROM cdt.roles;
SELECT pg_catalog.setval('cdt.companies_id_seq', COALESCE(MAX(id), 1), COUNT(*) > 0) FROM cdt.companies;
SELECT pg_catalog.setval('cdt.vendors_id_seq', COALESCE(MAX(id), 1), COUNT(*) > 0) FROM cdt.vendors;
SELECT pg_catalog.setval('cdt.customers_id_seq', COALESCE(MAX(id), 1), COUNT(*) > 0) FROM cdt.customers;
SELECT pg_catalog.setval('cdt.products_id_seq', COALESCE(MAX(id), 1), COUNT(*) > 0) FROM cdt.products;
SELECT pg_catalog.setval('cdt.product_prices_id_seq', COALESCE(MAX(id), 1), COUNT(*) > 0) FROM cdt.product_prices;
SELECT pg_catalog.setval('cdt.tax_settings_id_seq', COALESCE(MAX(id), 1), COUNT(*) > 0) FROM cdt.tax_settings;

-- Mark the included baseline migrations as applied for the standard migrator.
INSERT INTO cdt.schema_migrations (version) VALUES
    ('0001_init_schema.sql'),
    ('0002_milestone3_indexes.sql'),
    ('0003_milestone4_sales_shipping.sql'),
    ('0004_milestone5_tax_invoicing_dashboard.sql'),
    ('0005_milestone6_workflow_details.sql'),
    ('0006_readonly_executive_roles.sql'),
    ('0007_dashboard_filters_company_logo_master_roles.sql');

COMMIT;
