
## Tasklist
[x] Design struct folder for project
[x] Design struct database
[] Design workflow
[] Integration all tool with working with workflow


## Database

```mysql
CREATE TABLE targets (
    id INT AUTO_INCREMENT PRIMARY KEY, 
    target_type ENUM('domain', 'ip') NOT NULL,
    target_value VARCHAR(255) NOT NULL
);
```

```mysql
CREATE TABLE runs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    target_id INT NOT NULL,
    workflow_id INT NOT NULL,
    status VARCHAR(50) DEFAULT 'pending', -- pending, running, completed, failed
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (target_id) REFERENCES targets(id),
    FOREIGN KEY (workflow_id) REFERENCES workflows(id)
);
```

```mysql
CREATE TABLE runs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    target_id INT NOT NULL,
    workflow_id INT NOT NULL,
    schedule_id INT DEFAULT NULL, -- Liên kết tới schedules nếu được lên lịch
    status VARCHAR(50) DEFAULT 'pending', -- pending, running, completed, failed
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP DEFAULT NULL,
    FOREIGN KEY (target_id) REFERENCES targets(id),
    FOREIGN KEY (workflow_id) REFERENCES workflows(id),
    FOREIGN KEY (schedule_id) REFERENCES schedules(id)
);
```


```mysql
CREATE TABLE subdomains (
    id INT AUTO_INCREMENT PRIMARY KEY,
    target_id INT NOT NULL,
    subdomain VARCHAR(255) NOT NULL,
    status_code INT NOT NULL,
    has_https BOOLEAN NOT NULL,
    cert_expiry DATETIME,
    ssl_version VARCHAR(20),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (target_id) REFERENCES targets(id)
);
```

```mysql
CREATE TABLE ports (
    id INT AUTO_INCREMENT PRIMARY KEY,
    target_id INT NOT NULL,
    subdomain_id INT NOT NULL,
    run_id INT NOT NULL,
    port INT NOT NULL,
    service_name VARCHAR(255), -- Dịch vụ phát hiện trên port
    version VARCHAR(255),
    status ENUM('open', 'closed', 'filtered') NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (subdomain_id) REFERENCES subdomains(id),
    FOREIGN KEY (target_id) REFERENCES targets(id),
    FOREIGN KEY (run_id) REFERENCES runs(id)
);
```

```mysql
CREATE TABLE dirsearch_results (
    id INT AUTO_INCREMENT PRIMARY KEY,
    target_id INT NOT NULL,
    subdomain_id INT NOT NULL,
    run_id INT NOT NULL,
    path VARCHAR(255) NOT NULL,
    status_code INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (subdomain_id) REFERENCES subdomains(id),
    FOREIGN KEY (target_id) REFERENCES targets(id),
    FOREIGN KEY (run_id) REFERENCES runs(id)
);
```

```mysql
CREATE TABLE jsfinder_results (
    id INT AUTO_INCREMENT PRIMARY KEY,
    target_id INT NOT NULL,
    subdomain_id INT NOT NULL,
    run_id INT NOT NULL,
    js_url VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (subdomain_id) REFERENCES subdomains(id),
    FOREIGN KEY (target_id) REFERENCES targets(id),
    FOREIGN KEY (run_id) REFERENCES runs(id)
);
```


```mysql
CREATE TABLE users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    role ENUM('admin', 'member', 'auditor') DEFAULT 'member' NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

```mysql
CREATE TABLE workflows (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL, -- Sửa từ TEXT thành VARCHAR
    description TEXT,
    yaml_content TEXT,
    file_path VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

```mysql
CREATE TABLE fingerprint_results (
    id INT AUTO_INCREMENT PRIMARY KEY,
    target_id INT NOT NULL, -- Links to the targets table
    subdomain_id INT NOT NULL, -- Links to the subdomains table
    category VARCHAR(255), -- The category of the technology (e.g., PaaS, JavaScript frameworks)
    application VARCHAR(255) NOT NULL, -- The application or framework name (e.g., Vercel, React, Next.js)
    version VARCHAR(255), -- The version detected (if any)
    title VARCHAR(255), -- Title of the web page (if available)
    matched_at VARCHAR(255), -- Where the match was found (e.g., specific URL or location)
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (target_id) REFERENCES targets(id),
    FOREIGN KEY (subdomain_id) REFERENCES subdomains(id)
);
```

```mysql
CREATE TABLE schedules (
    id INT AUTO_INCREMENT PRIMARY KEY,
    target_id INT NOT NULL,
    workflow_id INT NOT NULL,
    schedule_time DATETIME, -- Thời gian bắt đầu task
    repeat_interval VARCHAR(50), -- Định kỳ (e.g., daily, weekly)
    status ENUM('scheduled', 'completed', 'failed') DEFAULT 'scheduled',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (target_id) REFERENCES targets(id),
    FOREIGN KEY (workflow_id) REFERENCES workflows(id)
);
```

```mysql
CREATE TABLE nuclei_results (
    id INT AUTO_INCREMENT PRIMARY KEY,
    target_id INT NOT NULL,
    subdomain_id INT NOT NULL,
    run_id INT NOT NULL,
    template_id VARCHAR(255) NOT NULL,
    template_url VARCHAR(500),
    vulnerability_name VARCHAR(500) NOT NULL,
    description TEXT,
    severity ENUM('critical', 'high', 'medium', 'low', 'info') NOT NULL,
    tags TEXT, -- Comma-separated tags
    authors VARCHAR(500), -- Comma-separated authors
    host VARCHAR(255) NOT NULL,
    matched_at VARCHAR(500),
    extracted_results JSON, -- Store extracted results as JSON
    request_data TEXT, -- Full HTTP request
    response_data TEXT, -- Full HTTP response
    ip_address VARCHAR(45), -- IPv4 or IPv6 address
    cve_ids VARCHAR(500), -- Comma-separated CVE IDs
    cwe_ids VARCHAR(500), -- Comma-separated CWE IDs
    cvss_score DECIMAL(3,1), -- CVSS score (0.0 to 10.0)
    curl_command TEXT, -- cURL command equivalent
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (target_id) REFERENCES targets(id),
    FOREIGN KEY (subdomain_id) REFERENCES subdomains(id),
    FOREIGN KEY (run_id) REFERENCES runs(id),
    INDEX idx_target_run (target_id, run_id),
    INDEX idx_subdomain_run (subdomain_id, run_id),
    INDEX idx_severity (severity),
    INDEX idx_template_id (template_id)
);
```