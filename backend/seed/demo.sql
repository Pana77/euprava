-- Demonstration data for local development only.
INSERT INTO publishers(id,name) VALUES ('10000000-0000-4000-8000-000000000001','Demonstration Public Institute') ON CONFLICT DO NOTHING;
INSERT INTO categories(id,name) VALUES
('20000000-0000-4000-8000-000000000001','transport'),
('20000000-0000-4000-8000-000000000002','education'),
('20000000-0000-4000-8000-000000000003','environment'),
('20000000-0000-4000-8000-000000000004','economy') ON CONFLICT DO NOTHING;
INSERT INTO datasets(id,publisher_id,title,description,status,published_at,updated_at)
SELECT ('30000000-0000-4000-8000-'||lpad(i::text,12,'0'))::uuid,'10000000-0000-4000-8000-000000000001',
title,description,'published','2026-12-01','2026-12-01'
FROM (VALUES (1,'Monthly transport statistics','Demonstration counts of trips by month.'),
(2,'School enrollment overview','Demonstration enrollment counts by year.'),
(3,'Air quality overview','Demonstration air quality measurements.'),
(4,'Regional economic indicators','Demonstration regional indicators.')) AS x(i,title,description) ON CONFLICT DO NOTHING;
INSERT INTO dataset_categories(dataset_id,category_id)
SELECT ('30000000-0000-4000-8000-'||lpad(i::text,12,'0'))::uuid,('20000000-0000-4000-8000-'||lpad(i::text,12,'0'))::uuid FROM generate_series(1,4) i ON CONFLICT DO NOTHING;
INSERT INTO dataset_versions(id,dataset_id,version_number,schema_definition,published_at)
SELECT ('40000000-0000-4000-8000-'||lpad(i::text,12,'0'))::uuid,('30000000-0000-4000-8000-'||lpad(i::text,12,'0'))::uuid,1,'{"demo":true}'::jsonb,'2026-12-01' FROM generate_series(1,4) i ON CONFLICT DO NOTHING;
INSERT INTO dataset_records(version_id,row_number,data)
SELECT ('40000000-0000-4000-8000-'||lpad(i::text,12,'0'))::uuid,j,jsonb_build_object('period','2026-'||lpad(j::text,2,'0'),'value',i*100+j*17)
FROM generate_series(1,4) i CROSS JOIN generate_series(1,6) j ON CONFLICT DO NOTHING;
