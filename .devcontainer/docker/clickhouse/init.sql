CREATE DATABASE IF NOT EXISTS gin_logs;

CREATE TABLE IF NOT EXISTS gin_logs.http_logs (
    id UUID DEFAULT generateUUIDv4(),
    timestamp DateTime64(3) DEFAULT now64(3),
    level String DEFAULT 'INFO',
    method String,
    path String,
    status_code UInt16,
    latency Float64,
    client_ip String,
    user_agent String,
    request_id String,
    request_body String,
    response_body String,
    error_message String,
    user_id String,
    error_code Int32,
    trace_id String,
    span_id String,
    service_name String DEFAULT 'gin-app',
    environment String DEFAULT 'development',
    INDEX idx_timestamp timestamp TYPE minmax GRANULARITY 1,
    INDEX idx_path path TYPE bloom_filter GRANULARITY 3,
    INDEX idx_status status_code TYPE minmax GRANULARITY 1,
    INDEX idx_level level TYPE minmax GRANULARITY 1,
    INDEX idx_trace trace_id TYPE bloom_filter GRANULARITY 3
) ENGINE = MergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (timestamp, trace_id)
TTL timestamp + INTERVAL 30 DAY
SETTINGS index_granularity = 8192;

CREATE TABLE IF NOT EXISTS gin_logs.application_logs (
    id UUID DEFAULT generateUUIDv4(),
    timestamp DateTime64(3) DEFAULT now64(3),
    level String,
    message String,
    caller String,
    stack_trace String,
    fields String,
    service_name String DEFAULT 'gin-app',
    INDEX idx_timestamp timestamp TYPE minmax GRANULARITY 1,
    INDEX idx_level level TYPE minmax GRANULARITY 1
) ENGINE = MergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (timestamp, id)
TTL timestamp + INTERVAL 30 DAY
SETTINGS index_granularity = 8192;

CREATE TABLE IF NOT EXISTS gin_logs.error_logs (
    id UUID DEFAULT generateUUIDv4(),
    timestamp DateTime64(3) DEFAULT now64(3),
    error_code Int32,
    error_message String,
    stack_trace String,
    context String,
    request_id String,
    trace_id String,
    service_name String DEFAULT 'gin-app',
    INDEX idx_timestamp timestamp TYPE minmax GRANULARITY 1,
    INDEX idx_error_code error_code TYPE minmax GRANULARITY 1
) ENGINE = MergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (timestamp, error_code)
TTL timestamp + INTERVAL 90 DAY
SETTINGS index_granularity = 8192;
