create type notification_channel as enum (
    'email',
    'sms',
    'in_app'
);

create type notification_status as enum (
    'pending',
    'processing',
    'delivered',
    'failed'
);

create table if not exists notifications (
    id uuid primary key default gen_random_uuid(),
    recipient varchar(255) not null,
    channel notification_channel not null,
    template_id varchar(100),
    payload jsonb not null,
    status notification_status not null default 'pending',
    retry_count int not null default 0,
    error_reason text,
    created_at timestamp with time zone default now(),
    updated_at timestamp with time zone default now()
);

create index idx_notifications_status on notifications (status);
create index idx_notifications_recipient on notifications (recipient);