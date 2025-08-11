insert into users (id, name, email)
values 
  (gen_random_uuid(), 'Ada Lovelace', 'ada@example.com'),
  (gen_random_uuid(), 'Alan Turing', 'alan@example.com')
on conflict do nothing;
