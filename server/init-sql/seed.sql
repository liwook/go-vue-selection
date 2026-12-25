-- 演示种子数据（PostgreSQL）
-- 由 init.sql 之后的脚本按顺序自动加载（PG /docker-entrypoint-initdb.d/ 按文件名字典序执行）。
-- 说明：
--   1. 所有雪花 ID 均由保留机器号 1023 离线预生成（线上服务节点只用 0~1022），
--      因此固定写死也不会与运行时 snowflake.GenID() 产生的 ID 冲突。
--   2. 密码为 111111 的 bcrypt 哈希（盐内嵌，与登录校验逻辑一致）。
--   3. 全部使用 INSERT ... ON CONFLICT DO NOTHING，不含 DROP/TRUNCATE，可安全重复执行。
--   4. 按外键依赖顺序插入：users → user_role → attr → attr_value → spu → 从表 → sku → 从表。

-- =========================================================
-- 系统用户与角色关联
-- =========================================================
INSERT INTO app.users (user_id, username, password, name, phone, avatar) VALUES
(2136380007121940480, 'admin', '$2a$10$gL.lspYQgn/B6ysZ/Z0VN.KkrQpA5DBJTMmv9xZtUvnm48naflFsS', '管理员', '13800138000', '/api/static/img/avatar/admin.gif'),
(2136380007121940481, 'user',  '$2a$10$gL.lspYQgn/B6ysZ/Z0VN.KkrQpA5DBJTMmv9xZtUvnm48naflFsS', '李四',   '13800138001', '/api/static/img/avatar/user.png')
ON CONFLICT DO NOTHING;

INSERT INTO app.user_role (user_id, role_id) VALUES
(2136380007121940480, 1),
(2136380007121940481, 2)
ON CONFLICT DO NOTHING;

-- =========================================================
-- 平台属性 attr / attr_value（category3_id = 61 手机）
-- =========================================================
INSERT INTO app.attr (attr_id, attr_name, category_id) VALUES
(2136380007121940482, '手机一级', 61),
(2136380007121940483, '电池容量', 61),
(2136380007121940484, '运行内存', 61),
(2136380007121940485, '机身内存', 61),
(2136380007121940486, 'CPU型号', 61)
ON CONFLICT DO NOTHING;

INSERT INTO app.attr_value (attr_value_id, value_name, attr_id) VALUES
(2136380007121940487, '安卓手机',       2136380007121940482),
(2136380007121940488, '苹果手机',       2136380007121940482),
(2136380007121940489, '安卓手机222',    2136380007121940482),
(2136380007121940490, '小米手机',       2136380007121940482),
(2136380007121940491, '1200mAh以下',    2136380007121940483),
(2136380007121940492, '3000mAh以上',    2136380007121940483),
(2136380007121940493, '1200mAh到3000mAh', 2136380007121940483),
(2136380007121940494, '128G',           2136380007121940484),
(2136380007121940495, '6G',             2136380007121940484),
(2136380007121940496, '256G',           2136380007121940484),
(2136380007121940497, '32G',            2136380007121940485),
(2136380007121940498, '128G',           2136380007121940485),
(2136380007121940499, '512G',           2136380007121940485),
(2136380007121940500, '64G',            2136380007121940485),
(2136380007121940501, '256G',           2136380007121940485),
(2136380007121940502, '1T',             2136380007121940485),
(2136380007121940503, '骁龙730G',       2136380007121940486),
(2136380007121940504, '麒麟990',        2136380007121940486)
ON CONFLICT DO NOTHING;

-- =========================================================
-- SPU 及其从表（category3_id = 61，tm_id = 3 OPPO）
-- =========================================================
INSERT INTO app.spu (spu_id, spu_name, description, category3_id, tm_id) VALUES
(2136380007121940505, 'oppo find x7 pro', 'oppo find x7 pro 是 OPPO 旗下的一款手机，于 2021 年发布。', 61, 3)
ON CONFLICT DO NOTHING;

INSERT INTO app.spu_image_list (image_id, image_name, image_url, spu_id) VALUES
(2136380007121940506, 'oppo', '/api/static/img/product/default/oppo1.jpeg', 2136380007121940505),
(2136380007121940507, 'oppo', '/api/static/img/product/default/oppo2.jpeg', 2136380007121940505),
(2136380007121940508, 'oppo', '/api/static/img/product/default/oppo3.jpeg', 2136380007121940505),
(2136380007121940509, 'oppo', '/api/static/img/product/default/oppo4.jpeg', 2136380007121940505)
ON CONFLICT DO NOTHING;

INSERT INTO app.spu_sale_attr (spu_sale_attr_id, base_sale_attr_id, sale_attr_name, spu_id) VALUES
(2136380007121940510, 1, '颜色', 2136380007121940505),
(2136380007121940511, 2, '版本', 2136380007121940505)
ON CONFLICT DO NOTHING;

INSERT INTO app.sale_attr_value (sale_attr_value_id, spu_id, sale_attr_id, sale_attr_value_name) VALUES
(2136380007121940512, 2136380007121940505, 1, '粉色'),
(2136380007121940513, 2136380007121940505, 1, '红色'),
(2136380007121940514, 2136380007121940505, 2, 'K1'),
(2136380007121940515, 2136380007121940505, 2, 'K2')
ON CONFLICT DO NOTHING;

-- =========================================================
-- SKU 及其从表（price_cent 单位：分；weight_mg 单位：毫克）
-- =========================================================
INSERT INTO app.sku (sku_id, spu_id, category3_id, tm_id, sku_name, weight_mg, price_cent, sku_desc, is_sale) VALUES
(2136380007121940516, 2136380007121940505, 61, 3, 'oppo find x7', 201000, 450000, '松影墨韵 | 大漠银月 | 海阔天空', false)
ON CONFLICT DO NOTHING;

INSERT INTO app.sku_attr_value (sku_attr_value_id, attr_id, sku_id, attr_value_id) VALUES
(2136380007121940517, 2136380007121940482, 2136380007121940516, 2136380007121940487),
(2136380007121940518, 2136380007121940483, 2136380007121940516, 2136380007121940491),
(2136380007121940519, 2136380007121940484, 2136380007121940516, 2136380007121940494),
(2136380007121940520, 2136380007121940485, 2136380007121940516, 2136380007121940497),
(2136380007121940521, 2136380007121940486, 2136380007121940516, 2136380007121940503)
ON CONFLICT DO NOTHING;

INSERT INTO app.sku_image (image_id, sku_id, image_url, spu_image_id, is_default) VALUES
(2136380007121940522, 2136380007121940516, '/api/static/img/product/default/oppo1.jpeg', 2136380007121940506, true),
(2136380007121940523, 2136380007121940516, '/api/static/img/product/default/oppo2.jpeg', 2136380007121940507, false),
(2136380007121940524, 2136380007121940516, '/api/static/img/product/default/oppo3.jpeg', 2136380007121940508, false),
(2136380007121940525, 2136380007121940516, '/api/static/img/product/default/oppo4.jpeg', 2136380007121940509, false)
ON CONFLICT DO NOTHING;

INSERT INTO app.sku_sale_attr_value (sku_sale_attr_value_id, sku_id, sale_attr_value_id) VALUES
(2136380007121940526, 2136380007121940516, 2136380007121940512),
(2136380007121940527, 2136380007121940516, 2136380007121940514)
ON CONFLICT DO NOTHING;
