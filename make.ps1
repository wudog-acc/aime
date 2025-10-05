# make.ps1 - Windows PowerShell 版本构建脚本

# 获取环境变量
$GOHOSTOS = (go env GOHOSTOS)
$GOPATH = (go env GOPATH)
$VERSION = (git describe --tags --always)

# 查找 .proto 文件
if ($GOHOSTOS -eq "windows") {
    # 使用相对路径而不是绝对路径
    $INTERNAL_PROTO_FILES = (Get-ChildItem -Path "internal" -Filter "*.proto" -Recurse | ForEach-Object { $_.FullName.Replace($PWD.Path + "\", "").Replace("\", "/") })
    $API_PROTO_FILES = (Get-ChildItem -Path "api" -Filter "*.proto" -Recurse | ForEach-Object { $_.FullName.Replace($PWD.Path + "\", "").Replace("\", "/") })
} else {
    # 非 Windows 系统保持原逻辑
    $INTERNAL_PROTO_FILES = (find internal -name "*.proto")
    $API_PROTO_FILES = (find api -name "*.proto")
}

function Init {
    # 初始化环境
    Write-Host "Initializing environment..." -ForegroundColor Green
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
    go install github.com/go-kratos/kratos/cmd/kratos/v2@latest
    go install github.com/go-kratos/kratos/cmd/protoc-gen-go-http/v2@latest
    go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest
    go install github.com/google/wire/cmd/wire@latest
    Write-Host "Environment initialization completed" -ForegroundColor Green
}

function Config {
    # 生成内部 proto
    Write-Host "Generating internal proto files..." -ForegroundColor Green
    protoc --proto_path=./internal `
           --proto_path=./third_party `
           --go_out=paths=source_relative:./internal `
           $INTERNAL_PROTO_FILES
    Write-Host "Internal proto generation completed" -ForegroundColor Green
}

function Api {
    # 生成 API proto
    Write-Host "Generating API proto files..." -ForegroundColor Green
    protoc --proto_path=./api `
           --proto_path=./third_party `
           --go_out=paths=source_relative:./api `
           --go-http_out=paths=source_relative:./api `
           --go-grpc_out=paths=source_relative:./api `
           --openapi_out=fq_schema_naming=true,default_response=false:. `
           $API_PROTO_FILES
    Write-Host "API proto generation completed" -ForegroundColor Green
}

function Build {
    # 构建
    Write-Host "Building project..." -ForegroundColor Green
    if (!(Test-Path "bin")) {
        New-Item -ItemType Directory -Path "bin" | Out-Null
    }
    go build -ldflags "-X main.Version=$VERSION" -o ./bin/ ./...
    Write-Host "Build completed" -ForegroundColor Green
}

function Generate {
    # 生成代码
    Write-Host "Generating code..." -ForegroundColor Green
    go generate ./...
    go mod tidy
    Write-Host "Code generation completed" -ForegroundColor Green
}

function All {
    # 执行所有任务
    Write-Host "Starting all build tasks..." -ForegroundColor Yellow
    Api
    Config
    Generate
    Write-Host "All tasks completed" -ForegroundColor Green
}

function Help {
    # 显示帮助信息
    Write-Host ""
    Write-Host "Usage:" -ForegroundColor Cyan
    Write-Host " .\make.ps1 [function_name]" -ForegroundColor White
    Write-Host ""
    Write-Host "Available functions:" -ForegroundColor Cyan
    Write-Host " Init       Initialize development environment" -ForegroundColor Green
    Write-Host " Config     Generate internal proto files" -ForegroundColor Green
    Write-Host " Api        Generate API proto files" -ForegroundColor Green
    Write-Host " Build      Build project" -ForegroundColor Green
    Write-Host " Generate   Generate code and tidy dependencies" -ForegroundColor Green
    Write-Host " All        Execute all generation tasks (Api + Config + Generate)" -ForegroundColor Green
    Write-Host " Help       Show this help message" -ForegroundColor Green
    Write-Host ""
}

# 默认显示帮助
if ($args.Count -eq 0) {
    Help
} else {
    # 执行指定的函数
    & $args[0]
}