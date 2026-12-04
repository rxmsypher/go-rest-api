CREATE TABLE public.users (
	id int8 GENERATED ALWAYS AS IDENTITY( INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START 1 CACHE 1 NO CYCLE) NOT NULL,
	"name" varchar(100) NOT NULL,
	age int4 DEFAULT 0 NOT NULL,
	status varchar(30) DEFAULT 'active'::character varying NOT NULL,
	created_at timestamp DEFAULT CURRENT_TIMESTAMP NOT NULL,
	CONSTRAINT users_age_not_null NOT NULL age,
	CONSTRAINT users_created_at_not_null NOT NULL created_at,
	CONSTRAINT users_id_not_null NOT NULL id,
	CONSTRAINT users_name_not_null NOT NULL name,
	CONSTRAINT users_pkey PRIMARY KEY (id),
	CONSTRAINT users_status_not_null NOT NULL status
);

INSERT INTO public.users ("name",age,status,created_at) VALUES
	 ('User_2',36,'active','2026-12-02 16:43:42.150193'),
	 ('User_4',45,'active','2026-12-02 16:43:42.150193'),
	 ('User_5',37,'active','2026-12-02 16:43:42.150193'),
	 ('User_6',49,'inactive','2026-12-02 16:43:42.150193'),
	 ('User_7',53,'active','2026-12-02 16:43:42.150193'),
	 ('User_8',45,'active','2026-12-02 16:43:42.150193'),
	 ('User_9',29,'inactive','2026-12-02 16:43:42.150193'),
	 ('User_10',46,'active','2026-12-02 16:43:42.150193');
