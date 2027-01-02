-- =========================================================
-- TrackInv - Datos de demostración (seed idempotente)
-- =========================================================
-- Carga una cartera completa (Acciones/CEDEARs, Renta Fija con cronograma de pagos,
-- Criptomonedas, Stablecoins, Liquidez, Depósitos/Retiros y Evolución mensual)
-- para el primer usuario existente en `users`.
-- Si la tabla `users` está vacía, crea el usuario demo:
--   Email: demo@trackinv.com | Contraseña: Trackinv123!
-- =========================================================

BEGIN;

-- 1. Activos financieros de ejemplo
INSERT INTO activos_financieros (ticker, nombre, sector, pais, ratio_conversion, instrumento) VALUES
    ('NVDA',  'NVIDIA Corporation',          'Technology',             'EEUU',      24,  'Acciones'),
    ('AAPL',  'Apple Inc.',                  'Technology',             'EEUU',      20,  'Acciones'),
    ('MSFT',  'Microsoft Corporation',       'Technology',             'EEUU',      30,  'Acciones'),
    ('GOOGL', 'Alphabet Inc.',               'Communication Services', 'EEUU',      58,  'Acciones'),
    ('SPY',   'SPDR S&P 500 ETF Trust',      'ETF / Índice',           'EEUU',      20,  'Acciones'),
    ('IBIT',  'iShares Bitcoin Trust ETF',   'Financial Services',     'EEUU',      10,  'Acciones'),
    ('KO',    'The Coca-Cola Company',       'Consumer Defensive',     'EEUU',      5,   'Acciones'),
    ('MELI',  'MercadoLibre Inc.',           'Consumer Cyclical',      'Argentina', 120, 'Acciones'),
    ('YPFD',  'YPF S.A.',                    'Energy',                 'Argentina', 1,   'Acciones'),
    ('AL30',  'Bonar 2030 (Ley Argentina)',  'Soberano',               'Argentina', 1,   'RentaFija'),
    ('GD30',  'Global 2030 (Ley NY)',        'Soberano',               'Argentina', 1,   'RentaFija'),
    ('YMCHO', 'ON YPF Clase XXVIII',         'Corporativo',            'Argentina', 1,   'RentaFija'),
    ('TX26',  'Boncer 2026 (CER)',           'Soberano CER',           'Argentina', 1,   'RentaFija'),
    ('BTC',   'Bitcoin',                     'Criptomoneda',           'Global',    1,   'Criptomonedas'),
    ('ETH',   'Ethereum',                    'Criptomoneda',           'Global',    1,   'Criptomonedas'),
    ('SOL',   'Solana',                      'Criptomoneda',           'Global',    1,   'Criptomonedas'),
    ('USDT',  'Tether USD',                  'Stablecoin',             'Global',    1,   'Criptomonedas'),
    ('USDC',  'USD Coin',                    'Stablecoin',             'Global',    1,   'Criptomonedas')
ON CONFLICT (ticker) DO UPDATE
SET nombre           = EXCLUDED.nombre,
    sector           = EXCLUDED.sector,
    pais             = EXCLUDED.pais,
    ratio_conversion = EXCLUDED.ratio_conversion,
    instrumento      = EXCLUDED.instrumento;

-- 2. Cargar cartera para el primer usuario existente (o crear usuario demo si no existe ninguno)
DO $$
DECLARE
    v_user_id INTEGER;
    v_existing_ops INTEGER;
BEGIN
    SELECT id INTO v_user_id FROM users ORDER BY id ASC LIMIT 1;

    IF v_user_id IS NULL THEN
        INSERT INTO users (email, password, role, name, estado, email_verified, liquidez_ars, liquidez_usd)
        VALUES (
            'demo@trackinv.com',
            '$2a$10$FbGhbdCFc39c/IWO6ghKEunEJ.2PoqfcnRY6oWYiwD7oMCwrPJh3G',
            'USER',
            'Usuario Demo',
            'ACTIVO',
            TRUE,
            217500.0000,
            420.0000
        )
        RETURNING id INTO v_user_id;
    ELSE
        UPDATE users
        SET liquidez_ars = 217500.0000,
            liquidez_usd = 420.0000,
            updated_at   = CURRENT_TIMESTAMP
        WHERE id = v_user_id;
    END IF;

    SELECT COUNT(*) INTO v_existing_ops FROM operations WHERE user_id = v_user_id;
    IF v_existing_ops > 0 THEN
        RAISE NOTICE 'El usuario % ya tiene % operaciones cargadas; omitiendo inserción duplicada.', v_user_id, v_existing_ops;
        RETURN;
    END IF;

    -- Operaciones (22 registros: 18 compras + 4 ventas para poblar Operaciones, Acciones, Renta Fija, Cripto y Realizados)
    INSERT INTO operations (user_id, ticker, operation, instrumento, precio, moneda_precio, cantidad, total_usd, total_ars, fecha) VALUES
        -- Renta Fija
        (v_user_id, 'AL30',  'Compra', 'RentaFija',     0.6100,     'USD', 1000,   610.00,  732000.00, '2026-01-12 11:30:00-03'),
        -- Acciones / CEDEARs
        (v_user_id, 'AAPL',  'Compra', 'Acciones',      12600.0000, 'ARS', 60,     630.00,  756000.00, '2026-01-18 14:15:00-03'),
        (v_user_id, 'SPY',   'Compra', 'Acciones',      32400.0000, 'ARS', 20,     540.00,  648000.00, '2026-01-25 12:00:00-03'),
        (v_user_id, 'NVDA',  'Compra', 'Acciones',      6000.0000,  'ARS', 48,     240.00,  288000.00, '2026-02-10 15:20:00-03'),
        -- Criptomonedas
        (v_user_id, 'BTC',   'Compra', 'Criptomonedas', 82000.0000, 'USD', 0.0120, 984.00, 1180800.00, '2026-02-22 18:45:00-03'),
        -- Acciones / CEDEARs
        (v_user_id, 'MSFT',  'Compra', 'Acciones',      16000.0000, 'ARS', 60,     800.00,  960000.00, '2026-03-05 11:10:00-03'),
        (v_user_id, 'YPFD',  'Compra', 'Acciones',      44800.0000, 'ARS', 15,     560.00,  672000.00, '2026-03-20 13:40:00-03'),
        (v_user_id, 'KO',    'Compra', 'Acciones',      14400.0000, 'ARS', 30,     360.00,  432000.00, '2026-04-09 16:00:00-03'),
        -- Criptomonedas
        (v_user_id, 'ETH',   'Compra', 'Criptomonedas', 3550.0000,  'USD', 0.1500, 532.50,  665625.00, '2026-04-18 10:30:00-03'),
        -- Renta Fija
        (v_user_id, 'GD30',  'Compra', 'RentaFija',     0.6500,     'USD', 800,    520.00,  650000.00, '2026-05-03 12:15:00-03'),
        -- Acciones / CEDEARs
        (v_user_id, 'IBIT',  'Compra', 'Acciones',      3000.0000,  'ARS', 150,    360.00,  450000.00, '2026-05-14 14:50:00-03'),
        -- Renta Fija (ARS)
        (v_user_id, 'TX26',  'Compra', 'RentaFija',     1450.0000,  'ARS', 400,    430.00,  580000.00, '2026-06-05 11:00:00-03'),
        -- Criptomonedas
        (v_user_id, 'SOL',   'Compra', 'Criptomonedas', 165.0000,   'USD', 2.0000, 330.00,  419100.00, '2026-06-11 19:20:00-03'),
        -- Venta parcial (ganancia)
        (v_user_id, 'AAPL',  'Venta',  'Acciones',      14520.0000, 'ARS', 20,     242.00,  290400.00, '2026-06-20 15:10:00-03'),
        -- Más compras
        (v_user_id, 'NVDA',  'Compra', 'Acciones',      6375.0000,  'ARS', 48,     255.00,  306000.00, '2026-07-15 11:45:00-03'),
        (v_user_id, 'YMCHO', 'Compra', 'RentaFija',     1.0000,     'USD', 500,    500.00,  640000.00, '2026-08-02 12:30:00-03'),
        (v_user_id, 'SPY',   'Compra', 'Acciones',      36120.0000, 'ARS', 20,     565.00,  722400.00, '2026-08-18 14:20:00-03'),
        -- Venta parcial (ganancia)
        (v_user_id, 'MSFT',  'Venta',  'Acciones',      18240.0000, 'ARS', 30,     430.00,  547200.00, '2026-09-12 16:15:00-03'),
        -- Compras recientes
        (v_user_id, 'MELI',  'Compra', 'Acciones',      19600.0000, 'ARS', 30,     460.00,  588000.00, '2026-09-25 13:05:00-03'),
        (v_user_id, 'GOOGL', 'Compra', 'Acciones',      6530.0000,  'ARS', 58,     295.00,  378740.00, '2026-10-08 15:40:00-03'),
        -- Venta parcial cripto (ganancia)
        (v_user_id, 'BTC',   'Venta',  'Criptomonedas', 91000.0000, 'USD', 0.0020, 182.00,  236600.00, '2026-10-20 20:10:00-03'),
        -- Venta parcial acción (pérdida controlada)
        (v_user_id, 'YPFD',  'Venta',  'Acciones',      47400.0000, 'ARS', 5,      175.00,  237000.00, '2026-11-04 14:00:00-03');

    -- Stablecoins (liquidez cripto)
    INSERT INTO stablecoins (user_id, ticker, cantidad) VALUES
        (v_user_id, 'USDT', 850.00000000),
        (v_user_id, 'USDC', 420.00000000)
    ON CONFLICT (user_id, ticker) DO UPDATE SET cantidad = EXCLUDED.cantidad;

    -- Metadata de Renta Fija
    INSERT INTO renta_fija (user_id, ticker, vencimiento, fecha_inicio, fecha_fin, frecuencia) VALUES
        (v_user_id, 'AL30',  '2030-07-09 00:00:00-03', '2026-01-12 00:00:00-03', '2030-07-09 00:00:00-03', 'Semestral'),
        (v_user_id, 'GD30',  '2030-07-09 00:00:00-03', '2026-05-03 00:00:00-03', '2030-07-09 00:00:00-03', 'Semestral'),
        (v_user_id, 'YMCHO', '2028-02-15 00:00:00-03', '2026-08-02 00:00:00-03', '2028-02-15 00:00:00-03', 'Semestral'),
        (v_user_id, 'TX26',  '2027-11-09 00:00:00-03', '2026-06-05 00:00:00-03', '2027-11-09 00:00:00-03', 'Semestral')
    ON CONFLICT (user_id, ticker) DO UPDATE
    SET vencimiento = EXCLUDED.vencimiento,
        fecha_fin   = EXCLUDED.fecha_fin,
        frecuencia  = EXCLUDED.frecuencia;

    -- Cronograma de cupones y amortizaciones (pagados en 2026 + proyectados 2027-2030)
    INSERT INTO pagos_renta_fija (user_id, renta_fija_ticker, fecha, renta, amortizacion, moneda) VALUES
        -- AL30 (USD)
        (v_user_id, 'AL30',  '2026-07-09 00:00:00-03', 8.00,    90.00,     'USD'),
        (v_user_id, 'AL30',  '2027-01-09 00:00:00-03', 8.00,    90.00,     'USD'),
        (v_user_id, 'AL30',  '2027-07-09 00:00:00-03', 7.50,    90.00,     'USD'),
        (v_user_id, 'AL30',  '2028-01-09 00:00:00-03', 7.00,    90.00,     'USD'),
        (v_user_id, 'AL30',  '2028-07-09 00:00:00-03', 6.50,    90.00,     'USD'),
        (v_user_id, 'AL30',  '2029-01-09 00:00:00-03', 6.00,    90.00,     'USD'),
        (v_user_id, 'AL30',  '2029-07-09 00:00:00-03', 5.50,    90.00,     'USD'),
        (v_user_id, 'AL30',  '2030-01-09 00:00:00-03', 5.00,    90.00,     'USD'),
        (v_user_id, 'AL30',  '2030-07-09 00:00:00-03', 4.50,    140.00,    'USD'),
        -- GD30 (USD)
        (v_user_id, 'GD30',  '2026-07-09 00:00:00-03', 6.00,    64.00,     'USD'),
        (v_user_id, 'GD30',  '2027-01-09 00:00:00-03', 6.00,    64.00,     'USD'),
        (v_user_id, 'GD30',  '2027-07-09 00:00:00-03', 5.50,    64.00,     'USD'),
        (v_user_id, 'GD30',  '2028-01-09 00:00:00-03', 5.00,    64.00,     'USD'),
        (v_user_id, 'GD30',  '2028-07-09 00:00:00-03', 4.50,    64.00,     'USD'),
        (v_user_id, 'GD30',  '2029-01-09 00:00:00-03', 4.00,    64.00,     'USD'),
        (v_user_id, 'GD30',  '2029-07-09 00:00:00-03', 3.50,    64.00,     'USD'),
        (v_user_id, 'GD30',  '2030-01-09 00:00:00-03', 3.00,    64.00,     'USD'),
        (v_user_id, 'GD30',  '2030-07-09 00:00:00-03', 2.50,    192.00,    'USD'),
        -- YMCHO (ON Corporativa USD)
        (v_user_id, 'YMCHO', '2027-02-15 00:00:00-03', 21.25,   0.00,      'USD'),
        (v_user_id, 'YMCHO', '2027-08-15 00:00:00-03', 21.25,   0.00,      'USD'),
        (v_user_id, 'YMCHO', '2028-02-15 00:00:00-03', 21.25,   500.00,    'USD'),
        -- TX26 (Boncer ARS)
        (v_user_id, 'TX26',  '2026-11-09 00:00:00-03', 18000.00, 120000.00, 'ARS'),
        (v_user_id, 'TX26',  '2027-05-09 00:00:00-03', 22000.00, 350000.00, 'ARS'),
        (v_user_id, 'TX26',  '2027-11-09 00:00:00-03', 18000.00, 350000.00, 'ARS');

    -- Depósitos y retiros mensuales (12 meses de 2026 -> neto USD 9.000)
    INSERT INTO depositos (user_id, fecha, monto_ars, monto_usd) VALUES
        (v_user_id, '2026-01-05 10:00:00-03',  2160000.00,  1800.00),
        (v_user_id, '2026-02-05 10:00:00-03',  1089000.00,   900.00),
        (v_user_id, '2026-03-05 10:00:00-03',  1045500.00,   850.00),
        (v_user_id, '2026-04-05 10:00:00-03',   937500.00,   750.00),
        (v_user_id, '2026-05-05 10:00:00-03',  1016000.00,   800.00),
        (v_user_id, '2026-06-05 10:00:00-03',   903000.00,   700.00),
        (v_user_id, '2026-07-10 10:00:00-03',  -458500.00,  -350.00),
        (v_user_id, '2026-08-05 10:00:00-03',  1139000.00,   850.00),
        (v_user_id, '2026-09-05 10:00:00-03',  1027500.00,   750.00),
        (v_user_id, '2026-10-05 10:00:00-03',   910000.00,   650.00),
        (v_user_id, '2026-11-05 10:00:00-03',  1001000.00,   700.00),
        (v_user_id, '2026-12-05 10:00:00-03',   870000.00,   600.00);

    -- Evolución histórica mensual (para curva del Dashboard y variación mensual)
    INSERT INTO evoluciones (user_id, fecha, cartera_ars, cartera_usd) VALUES
        (v_user_id, '2026-01-31 23:59:00-03',  2220000.00,  1850.00),
        (v_user_id, '2026-02-28 23:59:00-03',  3448500.00,  2850.00),
        (v_user_id, '2026-03-31 23:59:00-03',  4698600.00,  3820.00),
        (v_user_id, '2026-04-30 23:59:00-03',  5700000.00,  4560.00),
        (v_user_id, '2026-05-31 23:59:00-03',  7023100.00,  5530.00),
        (v_user_id, '2026-06-30 23:59:00-03',  8230200.00,  6380.00),
        (v_user_id, '2026-07-31 23:59:00-03',  8174400.00,  6240.00),
        (v_user_id, '2026-08-31 23:59:00-03',  9849000.00,  7350.00),
        (v_user_id, '2026-09-30 23:59:00-03', 11261400.00,  8220.00),
        (v_user_id, '2026-10-31 23:59:00-03', 12446000.00,  8890.00),
        (v_user_id, '2026-11-30 23:59:00-03', 13699400.00,  9580.00),
        (v_user_id, '2026-12-31 23:59:00-03', 14674000.00, 10120.00);

    RAISE NOTICE 'Datos de ejemplo cargados correctamente para el usuario %.', v_user_id;
END $$;

COMMIT;
