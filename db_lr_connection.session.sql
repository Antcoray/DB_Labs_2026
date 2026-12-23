SELECT *
FROM payment pay
WHERE pay.created_at > '2026-11-20'::timestamptz;