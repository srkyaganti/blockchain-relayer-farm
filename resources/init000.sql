CREATE TABLE IF NOT EXISTS relay_requests
(
    id          INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    external_id VARCHAR(66)  NOT NULL,
    network     INT          NOT NULL,
    requester   VARCHAR(42)  NOT NULL,
    request     TEXT         NOT NULL,
    status      VARCHAR(255) NOT NULL,
    tx_hash     VARCHAR(66)  NULL,
    created_at  TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_external_id (external_id),
    INDEX idx_network (network),
    INDEX idx_from (requester),
    INDEX idx_created_at (created_at),
    INDEX idx_updated_at (updated_at)
);

CREATE TABLE IF NOT EXISTS relay_attempts
(
    id              INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    external_id     VARCHAR(36)  NOT NULL,
    network         INT          NOT NULL,
    request_id      VARCHAR(66)  NOT NULL,
    relayer_address VARCHAR(42)  NOT NULL,
    relayer_nonce   INT UNSIGNED NOT NULL,
    relayer_config  TEXT         NOT NULL,
    tx_hash         VARCHAR(66)  NOT NULL,
    status          VARCHAR(255) NOT NULL,
    created_at      TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_external_id (external_id),
    INDEX idx_request_id (request_id),
    INDEX idx_network_relayer_address (network, relayer_address),
    INDEX idx_relayer_nonce (relayer_nonce),
    INDEX idx_created_at (created_at),
    INDEX idx_updated_at (updated_at)
);