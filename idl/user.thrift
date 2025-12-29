namespace go user.rpc

// 用户状态枚举
enum UserStatus {
    PENDING = 0,    // 待激活
    ACTIVE = 1,     // 已激活
    BLOCKED = 2,    // 已封禁
}

// 用户基础信息
struct User {
    1: required string id,
    2: required string username,
    3: required string email,
    4: required UserStatus status,
    5: required i64 created_at,
    6: required i64 updated_at,
}

// 注册用户请求
struct RegisterUserRequest {
    1: required string username,
    2: required string email,
    3: required string password,
}

// 注册用户响应
struct RegisterUserResponse {
    1: required User user,
}

// 获取用户请求
struct GetUserRequest {
    1: required string user_id,
}

// 获取用户响应
struct GetUserResponse {
    1: required User user,
}

// 激活用户请求
struct ActivateUserRequest {
    1: required string user_id,
}

// 激活用户响应
struct ActivateUserResponse {
    1: required bool success,
}

// 封禁用户请求
struct BlockUserRequest {
    1: required string user_id,
    2: optional string reason,
}

// 封禁用户响应
struct BlockUserResponse {
    1: required bool success,
}

// 根据邮箱获取用户请求
struct GetUserByEmailRequest {
    1: required string email,
}

// 根据邮箱获取用户响应
struct GetUserByEmailResponse {
    1: optional User user,
}

// 用户RPC服务定义
service UserService {
    // 注册用户
    RegisterUserResponse RegisterUser(1: RegisterUserRequest req),

    // 获取用户信息
    GetUserResponse GetUser(1: GetUserRequest req),

    // 激活用户
    ActivateUserResponse ActivateUser(1: ActivateUserRequest req),

    // 封禁用户
    BlockUserResponse BlockUser(1: BlockUserRequest req),

    // 根据邮箱获取用户
    GetUserByEmailResponse GetUserByEmail(1: GetUserByEmailRequest req),
}
