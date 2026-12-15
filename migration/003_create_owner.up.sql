i ahve tcreate table public.owners (
  id uuid not null default gen_random_uuid (),
  name text not null,
  phone text null,
  email text null,
  address text null,
  contact_person_name text null,
  contact_person_phone text null,
  registered_at timestamp with time zone not null default now(),
  is_deleted boolean not null default false,
  deleted_at timestamp with time zone null,
  created_at timestamp with time zone not null default now(),
  updated_at timestamp with time zone not null default now(),
  password_hash text null,
  role character varying(20) not null default 'USER'::character varying,
  last_login_at timestamp with time zone null,
  user_id uuid null,
  status boolean not null default true,
  constraint owners_pkey primary key (id),
  constraint owners_user_id_key unique (user_id),
  constraint owners_user_id_fkey foreign KEY (user_id) references auth.users (id) on delete set null,
  constraint chk_owners_role check (
    (
      (role)::text = any (
        (
          array[
            'USER'::character varying,
            'ADMIN1'::character varying,
            'ADMIN2'::character varying
          ]
        )::text[]
      )
    )
  ),
  constraint chk_owners_status check (
    (
      (status)::text = any (
        array[
          ('ACTIVE'::character varying)::text,
          ('DISABLED'::character varying)::text
        ]
      )
    )
  )
) TABLESPACE pg_default;

create index IF not exists idx_owners_name on public.owners using btree (name) TABLESPACE pg_default;

create index IF not exists idx_owners_phone on public.owners using btree (phone) TABLESPACE pg_default;

create index IF not exists idx_owners_email on public.owners using btree (email) TABLESPACE pg_default;

create index IF not exists idx_owners_deleted on public.owners using btree (is_deleted) TABLESPACE pg_default;  and  i want make sure the uuid is genrated defaulr and i get this CREATE OWNER: ERROR: INVALID INPUT SYNTAX FOR TYPE UUID: \"\" (SQLSTATE 22P02) for this quey  query := `
        INSERT INTO public.owners (
            user_id,
            name,
            phone,
            email,
            address,
            contact_person_name,
            contact_person_phone,
            role
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING
            id,
            user_id,
            name,
            phone,
            email,
            address,
            contact_person_name,
            contact_person_phone,
            role,
            registered_at,
            is_deleted
    `

	result := &owner_model.Owner{}

	// Default role to USER if not provided.
	role := owner.Role
	if role == "" {
		role = "USER"
	}

	err := p.db.QueryRow(
		ctx,
		query,
		owner.UserID,
		owner.Name,
		owner.Phone,
		owner.Email,
		owner.Address,
		owner.ContactPersonName,
		owner.ContactPersonPhone,
		role,
	).Scan(
		&result.ID,
		&result.UserID,
		&result.Name,
		&result.Phone,
		&result.Email,
		&result.Address,
		&result.ContactPersonName,
		&result.ContactPersonPhone,
		&result.Role,
		&result.RegisteredAt,
		&result.IsDeleted,
	)

	if err != nil {
		return nil, fmt.Errorf("create owner: %w", err)
	}

	return result, nil and  i want you to updare this