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

CREATE TABLE item_isbns (
    item_id BIGINT NOT NULL PRIMARY KEY,
    isbn VARCHAR(13) NOT NULL,
    FOREIGN KEY (item_id) REFERENCES items (id),
    INDEX idx_item_isbns_isbn (isbn)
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
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE transaction_requests (
    id CHAR(36) NOT NULL PRIMARY KEY,
    item_id BIGINT NOT NULL,
    owner_kind ENUM('user', 'group') NOT NULL,
    owner_id VARCHAR(64) NOT NULL,
    borrower_id VARCHAR(64) NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    purpose TEXT NOT NULL,
    due_at DATETIME(6) NOT NULL,
    borrow_in_club_room BOOLEAN NOT NULL,
    status ENUM('pending', 'approved', 'rejected', 'cancelled') NOT NULL,
    created_at DATETIME(6) NOT NULL,
    decided_at DATETIME(6) NULL,
    decided_by VARCHAR(64) NULL,
    reply_message TEXT NOT NULL,
    FOREIGN KEY (item_id, owner_kind, owner_id)
        REFERENCES ownerships (item_id, owner_kind, owner_id) ON DELETE CASCADE,
    INDEX idx_request_ownership_status (item_id, owner_kind, owner_id, status),
    INDEX idx_request_borrower_status (borrower_id, status),
    CHECK (due_at > created_at),
    CHECK (
        (status = 'pending' AND decided_at IS NULL AND decided_by IS NULL)
        OR (status <> 'pending' AND decided_at IS NOT NULL AND decided_by IS NOT NULL)
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE transactions (
    id CHAR(36) NOT NULL PRIMARY KEY,
    item_id BIGINT NOT NULL,
    owner_kind ENUM('user', 'group') NOT NULL,
    owner_id VARCHAR(64) NOT NULL,
    borrower_id VARCHAR(64) NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    purpose TEXT NOT NULL,
    due_at DATETIME(6) NOT NULL,
    borrow_in_club_room BOOLEAN NOT NULL,
    request_id CHAR(36) NULL, -- policyがimmediateのときはNULL
    status ENUM('borrowed', 'returned') NOT NULL,
    checked_out_at DATETIME(6) NOT NULL,
    returned_at DATETIME(6) NULL,
    return_message TEXT NOT NULL,
    UNIQUE (request_id),
    FOREIGN KEY (request_id) REFERENCES transaction_requests (id) ON DELETE CASCADE,
    FOREIGN KEY (item_id, owner_kind, owner_id)
        REFERENCES ownerships (item_id, owner_kind, owner_id) ON DELETE CASCADE,
    INDEX idx_transaction_ownership_status (item_id, owner_kind, owner_id, status),
    INDEX idx_transaction_borrower_status (borrower_id, status),
    CHECK (due_at > checked_out_at),
    CHECK (
        (status = 'borrowed' AND returned_at IS NULL)
        OR (status = 'returned' AND returned_at IS NOT NULL)
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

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
    id CHAR(36) NOT NULL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    mime_type VARCHAR(127) NOT NULL,
    created_at DATETIME(6) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
