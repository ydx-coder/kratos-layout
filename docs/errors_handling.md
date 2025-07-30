
# ✅ 错误处理使用规范  
## 基于 `protoc-gen-go-kerrors` 的统一错误管理方案

## 🔑 核心理念

- **定义在 `.proto`**：所有业务错误集中声明。
- **生成靠工具**：通过 `protoc-gen-go-kerrors` 自动生成 Go 错误代码。
- **各层直接用, 无脑传**：通过 ec.XXX 直接用, data → biz → service → handler 层间无需包装或转换。
- **框架自动转**：Kratos 自动将错误映射为 HTTP 状态码与 JSON 响应。

> 📣 **一句话总结：定义在 proto，生成靠插件，各层直用和直传，框架兜底。**

---

## 1. 生成与引用

运行命令：
```bash
make errors
```

基于错误定义文件 `protos/errcodes/*.proto` 生成文件：`internalgen/errcodes/*_kerrors.pb.go`  

### ✅ 引用规范（统一别名 ）
```go
import ec "github.com/go-kratos/kratos-layout/internal/gen/errcodes" // 统一使用 ec (error code)
```

### ✅ 三种生成函数类型

| 类型 | 函数签名 | 用途 |
|------|--------|------|
| 判断函数 | `IsUserNotFound(err error) bool` | 类型检查 |
| 格式化创建 | `ErrorUserNotFoundf(format string, args ...)` | 动态消息 |
| 静态变量 | `var ErrorUserNotFound = ...` | 直接返回标准错误 |

---

## 2. 使用方式（分层实践）

### ✅ Data 层：包装底层错误
```go
func (r *UserRepo) FindByID(id int64) (*User, error) {
    err := r.db.QueryRow(...).Scan(&u)
    if errors.Is(err, sql.ErrNoRows) {
        return nil, ec.ErrorUserNotFound
    }
    return nil, ec.ErrorDatabaseError.WithCause(err)
}
```

### ✅ Biz 层：逻辑判断 + 透传
```go
func (s *UserUsecase) UpdateEmail(id int64, email string) error {
    user, err := s.repo.FindByID(id)
    if err != nil {
        return err
    }

    exists, _ := s.repo.ExistsByEmail(email)
    if exists {
        return ec.ErrorEmailAlreadyInUse.WithMetadata(map[string]string{
            "email": email,
        })
    }

    user.Email = email
    return s.repo.Save(user)
}
```

### ✅ Service 层：零处理，交给框架
```go
func (h *UserService) Get(ctx context.Context, req *pb.GetUserReq) (*pb.UserReply, error) {
    user, err := h.UserUsecase.GetUser(req.Id)
    if err != nil {
        return nil, err 
    }
    return convert(user), nil
}
```

### ✅ Domain 层: 核心业务规则校验
**职责**：复杂业务逻辑、跨字段关联、领域特定规则

```go
func (u *User) Validate() error {
    // buf.validate 无法处理的复杂业务规则
    if u.Role == UserRoleAdmin && u.Age < 18 {
        return ec.ErrorAgeRoleMismatch  // 管理员必须年满18岁
    }

    // 检查用户名是否包含敏感词
    if containsSensitiveWords(u.Name) {
        return ec.ErrorUsernameSensitiveWords
    }
    return nil
```

### ✅ API Proto 层：使用 buf.validate 完成基础格式校验
```protobuf
message CreateUserRequest {
    int32 age = 2 [(buf.validate.field).int32.gte = 0];
    string email = 3 [(buf.validate.field).string.email = true];
}
```
---


## 3. 最佳实践

| 场景 | 推荐做法 | 说明 |
|------|----------|-------|
| 数据库错误 | `ErrorDatabaseError.WithCause(err)` | 使用WithCause保留原始错误|
| 参数校验失败 | `ErrorInvalidInputf("年龄不能小于%d", 18)` |  带有动态参数的消息用 ErrorXXXf |
| 权限不足 | `ErrorPermissionDenied` | 静态消息用 ErrorXXX |
| 请求频繁 | `ErrorTooManyRequests.WithMetadata(...)` |使用 WithMetadata附加结构化信息|
| 第三方调用失败 | `ErrorThirdPartyFailed.WithCause(err)` |使用 WithCause 保留原始错误|


### ✅ 关键优势
- **统一错误源**：所有层都 import 同一个 `ec` 包
- **无脑透传**：无需理解错误类型，直接向上抛
- **框架处理**：Kratos 自动完成状态码映射
- **调试友好**：完整错误链 + metadata 支持
- **维护简单**：集中定义，变更影响清晰
- **`WithCause(err error)`**：保留原始错误链, 会出现在日志中, 不会返回给前端
- **`WithMetadata(map[string]string)`**：附加结构化信息,用于监控告警、前端提示、审计追踪。

## 4. 注意事项

- **错误码唯一性**：避免跨文件重复。
- **支持国际化**：建议 reason 固定英文，前端根据 code 显示本地化文案。
- **禁止泄露敏感信息**：不得在 message 或 metadata 中暴露密码、token 等。
- ️**元数据适度添加**：高频接口避免过多 metadata 影响性能。
- **向后兼容**：不要修改已发布的 error code 和 reason。
- **日志处理**: 不要在返回错误前打印日志, 中间件会打印
---
