-- 在 bluebell 数据库中创建用户表。
use bluebell
create table `user`(
    -- id 是 MySQL 自增主键，user_id 是应用生成的业务 ID。
    `id` bigint(20) not null auto_increment,
    `user_id` bigint(20) not null,
    `username` varchar(64) collate utf8mb4_general_ci not null,
    -- 注册时写入 bcrypt 密码哈希。
    `password` varchar(64) collate utf8mb4_general_ci not null,
    `email` varchar(64) collate utf8mb4_general_ci,
    `gender`tinyint(4)not null default 0,
    -- 插入时记录创建时间，修改记录时自动更新 update_time。
    `create_time` timestamp null default current_timestamp,
    `update_time` timestamp null default current_timestamp on update current_timestamp,
    primary key(`id`),
    -- 唯一索引约束用户名和业务 ID，防止数据库写入重复记录。
    unique key `idx_username` (`username`)using btree,
    unique key `idx_user_id` (`user_id`)using btree
)engine=InnoDB default charset=utf8mb4 collate=utf8mb4_general_ci;