-- ============================================
-- gin-kit 知识库数据库表结构
-- ============================================

CREATE DATABASE IF NOT EXISTS `gin_kit` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE `gin_kit`;

-- ----------------------------
-- 1. 知识库表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `knowledge` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `name` VARCHAR(255) NOT NULL COMMENT '知识库名称',
    `description` TEXT COMMENT '知识库描述',
    `creator_id` BIGINT UNSIGNED NOT NULL COMMENT '创建者ID',
    `space_id` BIGINT UNSIGNED COMMENT '空间ID',
    `status` TINYINT UNSIGNED DEFAULT 0 COMMENT '状态: 0=草稿, 1=启用, 2=停用, 3=已删除',
    `format_type` TINYINT UNSIGNED DEFAULT 0 COMMENT '格式类型: 0=text, 1=table, 2=image',
    `icon_uri` VARCHAR(512) COMMENT '图标URI',
    `doc_count` INT UNSIGNED DEFAULT 0 COMMENT '文档数量',
    `slice_count` INT UNSIGNED DEFAULT 0 COMMENT '切片数量',
    `config` TEXT COMMENT '配置JSON',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_creator_id` (`creator_id`),
    INDEX `idx_space_id` (`space_id`),
    INDEX `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='知识库表';

-- ----------------------------
-- 2. 文档表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `document` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `knowledge_id` BIGINT UNSIGNED NOT NULL COMMENT '知识库ID',
    `name` VARCHAR(500) NOT NULL COMMENT '文档名称',
    `type` TINYINT UNSIGNED DEFAULT 0 COMMENT '类型: 0=文件, 1=文本, 2=链接',
    `raw_content` LONGTEXT COMMENT '原始内容',
    `uri` VARCHAR(1000) COMMENT '文件URI',
    `file_extension` VARCHAR(20) COMMENT '文件扩展名',
    `status` TINYINT UNSIGNED DEFAULT 0 COMMENT '状态: 0=待处理, 1=解析中, 2=分块中, 3=向量化中, 4=完成, 5=失败, 6=已删除, 7=上传中, 8=已索引, 9=暂停',
    `error_msg` TEXT COMMENT '错误信息',
    `chunking_strategy` JSON COMMENT '分块策略配置',
    `parsing_strategy` JSON COMMENT '解析策略配置',
    `table_info` JSON COMMENT '表格信息',
    `slice_count` BIGINT UNSIGNED DEFAULT 0 COMMENT '切片数量',
    `char_count` BIGINT UNSIGNED DEFAULT 0 COMMENT '字符数量',
    `progress` TINYINT UNSIGNED DEFAULT 0 COMMENT '处理进度 0-100',
    `creator_id` BIGINT UNSIGNED COMMENT '创建者ID',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_knowledge_id` (`knowledge_id`),
    INDEX `idx_creator_id` (`creator_id`),
    INDEX `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='文档表';

-- ----------------------------
-- 3. 切片表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `slice` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `document_id` BIGINT UNSIGNED NOT NULL COMMENT '文档ID',
    `knowledge_id` BIGINT UNSIGNED NOT NULL COMMENT '知识库ID',
    `content` TEXT NOT NULL COMMENT '切片内容',
    `index_num` INT UNSIGNED COMMENT '切片序号',
    `char_count` INT UNSIGNED COMMENT '字符数量',
    `position` TEXT COMMENT '位置信息JSON',
    `status` TINYINT UNSIGNED DEFAULT 0 COMMENT '状态: 0=待审核, 1=已启用, 2=已禁用, 3=已删除',
    `metadata` TEXT COMMENT '元数据JSON',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_document_id` (`document_id`),
    INDEX `idx_knowledge_id` (`knowledge_id`),
    INDEX `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='切片表';

-- ----------------------------
-- 4. 审核记录表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `review` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `document_id` BIGINT UNSIGNED NOT NULL COMMENT '文档ID',
    `slice_id` BIGINT UNSIGNED COMMENT '切片ID',
    `knowledge_id` BIGINT UNSIGNED NOT NULL COMMENT '知识库ID',
    `type` VARCHAR(50) COMMENT '审核类型',
    `content` TEXT COMMENT '审核内容',
    `original_content` TEXT COMMENT '原始内容',
    `status` TINYINT UNSIGNED DEFAULT 0 COMMENT '状态: 0=待审核, 1=已通过, 2=已拒绝',
    `reviewer_id` BIGINT UNSIGNED COMMENT '审核人ID',
    `review_note` TEXT COMMENT '审核备注',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_document_id` (`document_id`),
    INDEX `idx_slice_id` (`slice_id`),
    INDEX `idx_knowledge_id` (`knowledge_id`),
    INDEX `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='审核记录表';

-- ----------------------------
-- 5. 用户表 (基础)
-- ----------------------------
CREATE TABLE IF NOT EXISTS `user` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `username` VARCHAR(100) NOT NULL COMMENT '用户名',
    `email` VARCHAR(255) NOT NULL COMMENT '邮箱',
    `password` VARCHAR(255) NOT NULL COMMENT '密码(加密)',
    `nickname` VARCHAR(100) COMMENT '昵称',
    `avatar` VARCHAR(500) COMMENT '头像URL',
    `status` TINYINT UNSIGNED DEFAULT 1 COMMENT '状态: 0=禁用, 1=启用',
    `last_login_at` DATETIME COMMENT '最后登录时间',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE INDEX `idx_username` (`username`),
    UNIQUE INDEX `idx_email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- ----------------------------
-- 6. Bot/Agent 表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `bot` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `name` VARCHAR(255) NOT NULL COMMENT 'Bot名称',
    `description` TEXT COMMENT 'Bot描述',
    `creator_id` BIGINT UNSIGNED NOT NULL COMMENT '创建者ID',
    `space_id` BIGINT UNSIGNED COMMENT '空间ID',
    `knowledge_ids` TEXT COMMENT '关联的知识库ID列表(JSON)',
    `prompt` TEXT COMMENT '系统提示词',
    `status` TINYINT UNSIGNED DEFAULT 0 COMMENT '状态: 0=草稿, 1=已发布, 2=已下线',
    `config` TEXT COMMENT '配置JSON',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_creator_id` (`creator_id`),
    INDEX `idx_space_id` (`space_id`),
    INDEX `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Bot表';

-- ----------------------------
-- 7. 示例表 (来自 gin-kit 脚手架)
-- ----------------------------
CREATE TABLE IF NOT EXISTS `example` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `name` VARCHAR(100) NOT NULL COMMENT '名称',
    `description` TEXT COMMENT '描述',
    `status` TINYINT UNSIGNED DEFAULT 1 COMMENT '状态: 0=禁用, 1=启用',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='示例表';
