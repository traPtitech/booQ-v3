-- MariaDB 向け概念スキーマ。既存 DB 用の migration ではない。
-- 文字列長・採番方法は説明用。ユーザーは別サービスが管理する。
-- user_id・borrower_id・decided_by は外部ユーザー ID。ローカルのユーザー表・FK は設けない。
-- 履歴保護のため FK は RESTRICT。所有者変更時の履歴保持は TODO(design D11)。

CREATE TABLE owner_groups (
    id VARCHAR(64) NOT NULL PRIMARY KEY
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE group_admins (
    group_id VARCHAR(64) NOT NULL,
    user_id VARCHAR(64) NOT NULL,
    PRIMARY KEY (group_id, user_id),
    FOREIGN KEY (group_id) REFERENCES owner_groups (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE items (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    img_url TEXT NOT NULL,
    created_at DATETIME(6) NOT NULL,
    updated_at DATETIME(6) NOT NULL,
    deleted_at DATETIME(6) NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE ownerships (
    item_id BIGINT NOT NULL,
    owner_kind ENUM('user', 'group') NOT NULL,
    owner_id VARCHAR(64) NOT NULL,
    quantity INT NOT NULL CHECK (quantity >= 0),
    policy ENUM('immediate', 'approval_required', 'disable') NOT NULL,
    memo TEXT NOT NULL,
    PRIMARY KEY (item_id, owner_kind, owner_id),
    FOREIGN KEY (item_id) REFERENCES items (id),
    INDEX idx_ownership_owner (owner_kind, owner_id)
    -- owner_kind=user の owner_id は外部サービスのユーザー ID。
    -- owner_kind=group は owner_groups.id。種類別の参照解決は業務側で行う。
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE transaction_requests (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    item_id BIGINT NOT NULL,
    owner_kind ENUM('user', 'group') NOT NULL,
    owner_id VARCHAR(64) NOT NULL,
    borrower_id VARCHAR(64) NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    purpose TEXT NOT NULL,
    starts_at DATETIME(6) NULL, -- NULL は通常申請。予約申請は開始時刻に未承認なら失効。
    due_at DATETIME(6) NOT NULL,
    borrow_in_club_room BOOLEAN NOT NULL,
    status ENUM('pending', 'approved', 'rejected', 'cancelled') NOT NULL,
    created_at DATETIME(6) NOT NULL,
    decided_at DATETIME(6) NULL,
    decided_by VARCHAR(64) NULL,
    reply_message TEXT NOT NULL,
    FOREIGN KEY (item_id, owner_kind, owner_id)
        REFERENCES ownerships (item_id, owner_kind, owner_id),
    CHECK (starts_at IS NULL OR (created_at < starts_at AND starts_at < due_at)),
    INDEX idx_request_ownership_status (item_id, owner_kind, owner_id, status),
    CHECK (
        (status = 'pending' AND decided_at IS NULL AND decided_by IS NULL)
        OR (status <> 'pending' AND decided_at IS NOT NULL AND decided_by IS NOT NULL)
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- 未受取のまま due_at に達した予約は照会時に失効と判定する。
CREATE TABLE reservations (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    item_id BIGINT NOT NULL,
    owner_kind ENUM('user', 'group') NOT NULL,
    owner_id VARCHAR(64) NOT NULL,
    borrower_id VARCHAR(64) NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    purpose TEXT NOT NULL,
    borrow_in_club_room BOOLEAN NOT NULL,
    starts_at DATETIME(6) NOT NULL,
    due_at DATETIME(6) NOT NULL,
    request_id BIGINT NULL,
    status ENUM('confirmed', 'checked_out', 'cancelled') NOT NULL,
    created_at DATETIME(6) NOT NULL,
    cancelled_at DATETIME(6) NULL,
    UNIQUE (request_id),
    FOREIGN KEY (request_id) REFERENCES transaction_requests (id),
    FOREIGN KEY (item_id, owner_kind, owner_id)
        REFERENCES ownerships (item_id, owner_kind, owner_id),
    INDEX idx_reservation_period (item_id, owner_kind, owner_id, status, starts_at, due_at),
    CHECK (created_at < starts_at AND starts_at < due_at),
    CHECK (
        (status = 'cancelled' AND cancelled_at IS NOT NULL)
        OR (status <> 'cancelled' AND cancelled_at IS NULL)
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE transactions (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    item_id BIGINT NOT NULL,
    owner_kind ENUM('user', 'group') NOT NULL,
    owner_id VARCHAR(64) NOT NULL,
    borrower_id VARCHAR(64) NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    purpose TEXT NOT NULL,
    due_at DATETIME(6) NOT NULL,
    borrow_in_club_room BOOLEAN NOT NULL,
    request_id BIGINT NULL, -- 通常申請の承認
    reservation_id BIGINT NULL, -- 予約の受取。元の申請は reservations.request_id を参照。
    status ENUM('borrowed', 'returned') NOT NULL,
    checked_out_at DATETIME(6) NOT NULL,
    returned_at DATETIME(6) NULL,
    return_message TEXT NOT NULL,
    UNIQUE (request_id),
    FOREIGN KEY (request_id) REFERENCES transaction_requests (id),
    FOREIGN KEY (item_id, owner_kind, owner_id)
        REFERENCES ownerships (item_id, owner_kind, owner_id),
    UNIQUE (reservation_id),
    FOREIGN KEY (reservation_id) REFERENCES reservations (id),
    CHECK (request_id IS NULL OR reservation_id IS NULL),
    CHECK (checked_out_at < due_at),
    INDEX idx_transaction_ownership_status (item_id, owner_kind, owner_id, status),
    CHECK (
        (status = 'borrowed' AND returned_at IS NULL)
        OR (status = 'returned' AND returned_at IS NOT NULL)
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- 同じ所有キーでの空き確認と確定は一体で扱う。申請中は数量を確保しない。
-- 承認時は通常申請なら貸出、予約申請なら予約を 1 件だけ作る。
-- 受取時は予約を checked_out に更新し、同じ所有キー・借り手・数量・利用条件で貸出を作る。
-- 有効な申請・確定予約があれば Policy 変更と削除を拒否。未返却の貸出も削除を妨げる。

CREATE TABLE likes (
    item_id BIGINT NOT NULL,
    user_id VARCHAR(64) NOT NULL,
    PRIMARY KEY (item_id, user_id),
    FOREIGN KEY (item_id) REFERENCES items (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE comments (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    item_id BIGINT NOT NULL,
    user_id VARCHAR(64) NOT NULL,
    text TEXT NOT NULL,
    created_at DATETIME(6) NOT NULL,
    updated_at DATETIME(6) NOT NULL,
    deleted_at DATETIME(6) NULL,
    FOREIGN KEY (item_id) REFERENCES items (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE tags (
    item_id BIGINT NOT NULL,
    name VARCHAR(191) NOT NULL,
    PRIMARY KEY (item_id, name),
    FOREIGN KEY (item_id) REFERENCES items (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE files (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    mime_type VARCHAR(127) NOT NULL,
    created_at DATETIME(6) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
