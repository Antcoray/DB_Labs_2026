-- Enable the seeded accounts with password shop-demo-2026.
UPDATE shop_user AS u
SET password_hash = demo.hash
FROM (
    VALUES
        ('admin@shop.by', '$2b$10$tQ6PGWZfE07QPSRlgBcvV.iM8PPoqw3X7/JKLC9wqKumcHM8p/j5y'),
        ('manager@shop.by', '$2b$10$LvMr1NfAk7H8K5NR8R4Sx.2Hw/47ynA.5cyTfpPTQ5UR3fhfeqtZm'),
        ('ivan@gmail.com', '$2b$10$tYHi3JiGWFYD1NyH9fPc..6v7I1wboO9Wwxe20qFrjssuTCFaBN8G'),
        ('anna@gmail.com', '$2b$10$CH3rr4PM48tGvmrVJ21CyO8WS54ySrUdzVDMPm6YcMFg7c3h1dxrq'),
        ('dmitry@gmail.com', '$2b$10$MRn4VL8bHFk51IHWQcg9S.m.NL3B683pjVSj3qHic4ChsgPAbbgZe'),
        ('alex@gmail.com', '$2b$10$C1OAjZL1ZyS30NND623kb.OFaIhLnqI.YURrzfv9bi0cgpGtml.bu')
) AS demo(email, hash)
WHERE u.email = demo.email AND u.password_hash = 'EXAMPLE_HASH';
