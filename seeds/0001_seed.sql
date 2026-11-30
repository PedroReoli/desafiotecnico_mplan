-- Seed idempotente dos cadastros de apoio (terminais, garagens, motoristas e veículos)

INSERT INTO terminals (code, city, timezone) VALUES
    ('BSB', 'Brasília', 'America/Sao_Paulo'),
    ('GYN', 'Goiânia', 'America/Sao_Paulo'),
    ('FOR', 'Fortaleza', 'America/Fortaleza'),
    ('CBA', 'Cuiabá', 'America/Cuiaba'),
    ('PVH', 'Porto Velho', 'America/Porto_Velho'),
    ('MAO', 'Manaus', 'America/Manaus')
ON CONFLICT (code) DO NOTHING;

INSERT INTO garages (code, name) VALUES
    ('GAR01', 'Garagem Central'),
    ('GAR02', 'Garagem Norte')
ON CONFLICT (code) DO NOTHING;

INSERT INTO drivers (registration, name, garage_code) VALUES
    ('12345', 'João Silva', 'GAR01'),
    ('00067890', 'Maria Souza', 'GAR01'),
    ('23456', 'Carlos Lima', 'GAR01'),
    ('34567', 'Ana Costa', 'GAR02')
ON CONFLICT (registration) DO NOTHING;

INSERT INTO vehicles (prefix, garage_code) VALUES
    ('40512', 'GAR01'),
    ('40513', 'GAR01'),
    ('50101', 'GAR02')
ON CONFLICT (prefix) DO NOTHING;
