# 🚚 CheYa 卡车监控平台 - API 开发文档

## 📋 目录

- [1. 概述](#1-概述)
- [2. 认证系统 API](#2-认证系统-api)
- [3. 车辆管理 API](#3-车辆管理-api)
- [4. 实时监控 API](#4-实时监控-api)
- [5. WebSocket 实时通信](#5-websocket-实时通信)
- [6. 错误码说明](#6-错误码说明)
- [7. 前端集成示例](#7-前端集成示例)

---

## 1. 概述

### 1.1 基础信息

- **Base URL**: `http://localhost:8080/api/v1`
- **协议**: HTTP/HTTPS
- **数据格式**: JSON
- **字符编码**: UTF-8
- **时区**: UTC+8 (Asia/Shanghai)

### 1.2 通用响应格式

#### 成功响应

```json
{
  "code": 200,
  "message": "success",
  "data": {
    // 实际数据
  },
  "timestamp": "2025-11-11T15:30:00Z"
}
```

#### 错误响应

```json
{
  "code": 400,
  "message": "参数错误",
  "error": "username is required",
  "timestamp": "2025-11-11T15:30:00Z"
}
```

### 1.3 请求头

所有需要认证的接口必须携带以下请求头：

```
Authorization: Bearer <JWT_TOKEN>
Content-Type: application/json
```

---

## 2. 认证系统 API

### 2.1 用户注册

**接口**: `POST /auth/register`

**描述**: 创建新用户账号

**请求参数**:

```json
{
  "username": "zhangsan",
  "password": "Password123!",
  "confirmPassword": "Password123!",
  "email": "zhangsan@example.com",
  "phone": "13800138000"
}
```

**参数说明**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 是 | 用户名，3-20字符 |
| password | string | 是 | 密码，至少8位，包含大小写字母和数字 |
| confirmPassword | string | 是 | 确认密码，需与password一致 |
| email | string | 否 | 邮箱地址 |
| phone | string | 否 | 手机号码 |

**响应示例**:

```json
{
  "code": 201,
  "message": "注册成功",
  "data": {
    "userId": "user_123456",
    "username": "zhangsan",
    "createdAt": "2025-11-11T15:30:00Z"
  }
}
```

---

### 2.2 用户登录

**接口**: `POST /auth/login`

**描述**: 用户登录获取访问令牌

**请求参数**:

```json
{
  "username": "zhangsan",
  "password": "Password123!"
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "登录成功",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refreshToken": "refresh_token_here",
    "expiresIn": 7200,
    "user": {
      "userId": "user_123456",
      "username": "zhangsan",
      "role": "admin"
    }
  }
}
```

---

### 2.3 刷新令牌

**接口**: `POST /auth/refresh`

**描述**: 使用 refresh token 获取新的 access token

**请求参数**:

```json
{
  "refreshToken": "refresh_token_here"
}
```

**响应**: 同登录接口

---

### 2.4 登出

**接口**: `POST /auth/logout`

**描述**: 用户登出，使当前 token 失效

**请求头**: 需要 Authorization

**响应示例**:

```json
{
  "code": 200,
  "message": "登出成功"
}
```

---

## 3. 车辆管理 API

### 3.1 获取车辆列表

**接口**: `GET /vehicles`

**描述**: 获取车队车辆列表

**请求头**: 需要 Authorization

**查询参数**:

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码，默认1 |
| pageSize | int | 否 | 每页数量，默认20 |
| status | string | 否 | 筛选状态：Online/Offline/Maintaining |
| keyword | string | 否 | 搜索关键词（VIN或车牌） |

**请求示例**:

```
GET /api/v1/vehicles?page=1&pageSize=20&status=Online
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total": 100,
    "page": 1,
    "pageSize": 20,
    "trucks": [
      {
        "id": "T-001",
        "vin": "LFV2A21K5H3012345",
        "licensePlate": "沪A88888",
        "status": "Online",
        "lastHeartbeat": "2025-11-11T15:30:00Z",
        "location": {
          "latitude": 31.230416,
          "longitude": 121.473701,
          "address": "上海市黄浦区"
        },
        "speed": 88,
        "battery": 72,
        "temperature": 22,
        "mode": "Autopilot_L4"
      }
    ]
  }
}
```

---

### 3.2 获取车辆详情

**接口**: `GET /vehicles/:id`

**描述**: 获取单个车辆的详细信息

**请求头**: 需要 Authorization

**路径参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| id | string | 车辆ID，如 T-001 |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": "T-001",
    "vin": "LFV2A21K5H3012345",
    "licensePlate": "沪A88888",
    "status": "Online",
    "lastHeartbeat": "2025-11-11T15:30:00Z",
    "location": {
      "latitude": 31.230416,
      "longitude": 121.473701,
      "address": "上海市黄浦区"
    },
    "telemetry": {
      "speed": 88,
      "battery": 72,
      "fuel": 45,
      "temperature": 22,
      "engineTemp": 85,
      "tirePressure": [2.3, 2.3, 2.4, 2.3],
      "mileage": 125000
    },
    "mode": "Autopilot_L4",
    "driver": {
      "name": "李师傅",
      "phone": "13800138000"
    },
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2025-11-11T15:30:00Z"
  }
}
```

---

### 3.3 更新车辆状态

**接口**: `PUT /vehicles/:id/status`

**描述**: 手动更改车辆状态（上线/下线/维护）

**请求头**: 需要 Authorization

**请求参数**:

```json
{
  "status": "Offline",
  "reason": "例行维护"
}
```

**参数说明**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| status | string | 是 | Online/Offline/Maintaining |
| reason | string | 否 | 状态变更原因 |

**响应示例**:

```json
{
  "code": 200,
  "message": "状态更新成功",
  "data": {
    "id": "T-001",
    "status": "Offline",
    "updatedAt": "2025-11-11T15:30:00Z"
  }
}
```

---

### 3.4 批量操作车辆

**接口**: `POST /vehicles/batch`

**描述**: 批量操作多辆车辆

**请求头**: 需要 Authorization

**请求参数**:

```json
{
  "action": "setStatus",
  "vehicleIds": ["T-001", "T-002", "T-003"],
  "params": {
    "status": "Offline"
  }
}
```

**响应示例**:

```json
{
  "code": 200,
  "message": "批量操作成功",
  "data": {
    "success": ["T-001", "T-002"],
    "failed": [
      {
        "id": "T-003",
        "reason": "车辆不存在"
      }
    ]
  }
}
```

---

## 4. 实时监控 API

### 4.1 获取实时车辆位置

**接口**: `GET /monitoring/locations`

**描述**: 获取所有在线车辆的实时位置信息

**请求头**: 需要 Authorization

**查询参数**:

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| bounds | string | 否 | 地图边界，格式：minLat,minLng,maxLat,maxLng |

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "vehicles": [
      {
        "id": "T-001",
        "licensePlate": "沪A88888",
        "location": {
          "latitude": 31.230416,
          "longitude": 121.473701
        },
        "heading": 45,
        "speed": 88,
        "status": "Online",
        "timestamp": "2025-11-11T15:30:00Z"
      }
    ]
  }
}
```

---

### 4.2 获取车辆历史轨迹

**接口**: `GET /monitoring/tracks/:id`

**描述**: 获取指定车辆的历史行驶轨迹

**请求头**: 需要 Authorization

**查询参数**:

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| startTime | string | 是 | 开始时间，ISO 8601格式 |
| endTime | string | 是 | 结束时间，ISO 8601格式 |

**请求示例**:

```
GET /api/v1/monitoring/tracks/T-001?startTime=2025-11-11T00:00:00Z&endTime=2025-11-11T23:59:59Z
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "vehicleId": "T-001",
    "points": [
      {
        "latitude": 31.230416,
        "longitude": 121.473701,
        "speed": 88,
        "timestamp": "2025-11-11T08:00:00Z"
      },
      {
        "latitude": 31.240416,
        "longitude": 121.483701,
        "speed": 85,
        "timestamp": "2025-11-11T08:05:00Z"
      }
    ],
    "totalDistance": 125.5,
    "totalDuration": 7200
  }
}
```

---

### 4.3 获取车辆统计数据

**接口**: `GET /monitoring/statistics`

**描述**: 获取车队的统计概览数据

**请求头**: 需要 Authorization

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "totalVehicles": 100,
    "onlineCount": 85,
    "offlineCount": 10,
    "maintainingCount": 5,
    "totalMileageToday": 12500,
    "avgSpeed": 75,
    "alertCount": 3
  }
}
```

---

## 5. WebSocket 实时通信

### 5.1 连接建立

**WebSocket URL**: `ws://localhost:8080/ws/realtime`

**连接参数**:

```
ws://localhost:8080/ws/realtime?token=<JWT_TOKEN>
```

### 5.2 消息格式

#### 客户端订阅消息

```json
{
  "type": "subscribe",
  "channels": ["vehicle.location", "vehicle.telemetry"],
  "vehicleIds": ["T-001", "T-002"]
}
```

#### 服务器推送 - 位置更新

```json
{
  "type": "location_update",
  "vehicleId": "T-001",
  "data": {
    "latitude": 31.230416,
    "longitude": 121.473701,
    "speed": 88,
    "heading": 45
  },
  "timestamp": "2025-11-11T15:30:00Z"
}
```

#### 服务器推送 - 遥测数据更新

```json
{
  "type": "telemetry_update",
  "vehicleId": "T-001",
  "data": {
    "battery": 72,
    "temperature": 22,
    "fuel": 45,
    "speed": 88
  },
  "timestamp": "2025-11-11T15:30:00Z"
}
```

#### 服务器推送 - 状态变更

```json
{
  "type": "status_change",
  "vehicleId": "T-001",
  "data": {
    "oldStatus": "Online",
    "newStatus": "Offline",
    "reason": "失去连接"
  },
  "timestamp": "2025-11-11T15:30:00Z"
}
```

#### 服务器推送 - 告警消息

```json
{
  "type": "alert",
  "vehicleId": "T-001",
  "data": {
    "level": "warning",
    "code": "HIGH_TEMP",
    "message": "发动机温度过高",
    "value": 105
  },
  "timestamp": "2025-11-11T15:30:00Z"
}
```

---

## 6. 错误码说明

### 6.1 HTTP 状态码

| 状态码 | 说明 |
|--------|------|
| 200 | 请求成功 |
| 201 | 创建成功 |
| 400 | 请求参数错误 |
| 401 | 未授权（token无效或过期） |
| 403 | 禁止访问（权限不足） |
| 404 | 资源不存在 |
| 409 | 冲突（如用户名已存在） |
| 500 | 服务器内部错误 |
| 503 | 服务暂时不可用 |

### 6.2 业务错误码

| 错误码 | 说明 |
|--------|------|
| 1001 | 用户名已存在 |
| 1002 | 密码格式不正确 |
| 1003 | 用户名或密码错误 |
| 1004 | token 已过期 |
| 1005 | token 无效 |
| 2001 | 车辆不存在 |
| 2002 | 车辆状态异常 |
| 2003 | 车辆已离线 |
| 3001 | 参数缺失 |
| 3002 | 参数格式错误 |
| 9999 | 未知错误 |

---

## 7. 前端集成示例

### 7.1 API 服务封装 (TypeScript)

创建 `src/services/api.ts`:

```typescript
import axios, { AxiosInstance, AxiosResponse } from 'axios'

// 响应数据类型
interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
  timestamp: string
}

// 创建 axios 实例
const apiClient: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 请求拦截器 - 添加 token
apiClient.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器 - 统一处理错误
apiClient.interceptors.response.use(
  (response: AxiosResponse<ApiResponse>) => {
    return response.data
  },
  (error) => {
    if (error.response) {
      switch (error.response.status) {
        case 401:
          // Token 过期，跳转到登录页
          localStorage.removeItem('token')
          window.location.href = '/login'
          break
        case 403:
          console.error('权限不足')
          break
        case 500:
          console.error('服务器错误')
          break
      }
    }
    return Promise.reject(error)
  }
)

export default apiClient
```

---

### 7.2 认证 API

创建 `src/services/auth.ts`:

```typescript
import apiClient from './api'

// 登录请求参数
interface LoginParams {
  username: string
  password: string
}

// 登录响应数据
interface LoginResponse {
  token: string
  refreshToken: string
  expiresIn: number
  user: {
    userId: string
    username: string
    role: string
  }
}

// 注册请求参数
interface RegisterParams {
  username: string
  password: string
  confirmPassword: string
  email?: string
  phone?: string
}

export const authApi = {
  // 登录
  login: (params: LoginParams) => {
    return apiClient.post<any, LoginResponse>('/auth/login', params)
  },

  // 注册
  register: (params: RegisterParams) => {
    return apiClient.post('/auth/register', params)
  },

  // 登出
  logout: () => {
    return apiClient.post('/auth/logout')
  },

  // 刷新 token
  refreshToken: (refreshToken: string) => {
    return apiClient.post<any, LoginResponse>('/auth/refresh', { refreshToken })
  },
}
```

---

### 7.3 车辆 API

创建 `src/services/vehicles.ts`:

```typescript
import apiClient from './api'

// 车辆数据类型
export interface Vehicle {
  id: string
  vin: string
  licensePlate: string
  status: 'Online' | 'Offline' | 'Maintaining'
  lastHeartbeat: string
  location: {
    latitude: number
    longitude: number
    address?: string
  }
  speed: number
  battery: number
  temperature: number
  mode: string
}

// 车辆列表响应
interface VehicleListResponse {
  total: number
  page: number
  pageSize: number
  trucks: Vehicle[]
}

// 车辆列表查询参数
interface VehicleListParams {
  page?: number
  pageSize?: number
  status?: string
  keyword?: string
}

export const vehicleApi = {
  // 获取车辆列表
  getList: (params?: VehicleListParams) => {
    return apiClient.get<any, VehicleListResponse>('/vehicles', { params })
  },

  // 获取车辆详情
  getDetail: (id: string) => {
    return apiClient.get<any, Vehicle>(`/vehicles/${id}`)
  },

  // 更新车辆状态
  updateStatus: (id: string, status: string, reason?: string) => {
    return apiClient.put(`/vehicles/${id}/status`, { status, reason })
  },

  // 批量操作
  batchOperation: (vehicleIds: string[], action: string, params: any) => {
    return apiClient.post('/vehicles/batch', { vehicleIds, action, params })
  },
}
```

---

### 7.4 监控 API

创建 `src/services/monitoring.ts`:

```typescript
import apiClient from './api'

export const monitoringApi = {
  // 获取实时位置
  getLocations: (bounds?: string) => {
    return apiClient.get('/monitoring/locations', { params: { bounds } })
  },

  // 获取历史轨迹
  getTracks: (vehicleId: string, startTime: string, endTime: string) => {
    return apiClient.get(`/monitoring/tracks/${vehicleId}`, {
      params: { startTime, endTime },
    })
  },

  // 获取统计数据
  getStatistics: () => {
    return apiClient.get('/monitoring/statistics')
  },
}
```

---

### 7.5 WebSocket 服务封装

创建 `src/services/websocket.ts`:

```typescript
class WebSocketService {
  private ws: WebSocket | null = null
  private reconnectTimer: number | null = null
  private messageHandlers: Map<string, Function[]> = new Map()

  connect(token: string) {
    const wsUrl = `ws://localhost:8080/ws/realtime?token=${token}`
    
    this.ws = new WebSocket(wsUrl)

    this.ws.onopen = () => {
      console.log('WebSocket 连接成功')
      this.clearReconnectTimer()
    }

    this.ws.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data)
        this.handleMessage(message)
      } catch (error) {
        console.error('解析消息失败:', error)
      }
    }

    this.ws.onerror = (error) => {
      console.error('WebSocket 错误:', error)
    }

    this.ws.onclose = () => {
      console.log('WebSocket 连接关闭')
      this.reconnect(token)
    }
  }

  // 订阅频道
  subscribe(channels: string[], vehicleIds?: string[]) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify({
        type: 'subscribe',
        channels,
        vehicleIds,
      }))
    }
  }

  // 注册消息处理器
  on(type: string, handler: Function) {
    if (!this.messageHandlers.has(type)) {
      this.messageHandlers.set(type, [])
    }
    this.messageHandlers.get(type)!.push(handler)
  }

  // 移除消息处理器
  off(type: string, handler: Function) {
    const handlers = this.messageHandlers.get(type)
    if (handlers) {
      const index = handlers.indexOf(handler)
      if (index > -1) {
        handlers.splice(index, 1)
      }
    }
  }

  // 处理收到的消息
  private handleMessage(message: any) {
    const handlers = this.messageHandlers.get(message.type)
    if (handlers) {
      handlers.forEach(handler => handler(message))
    }
  }

  // 重连
  private reconnect(token: string) {
    this.clearReconnectTimer()
    this.reconnectTimer = window.setTimeout(() => {
      console.log('尝试重新连接 WebSocket...')
      this.connect(token)
    }, 5000)
  }

  private clearReconnectTimer() {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
  }

  // 断开连接
  disconnect() {
    this.clearReconnectTimer()
    if (this.ws) {
      this.ws.close()
      this.ws = null
    }
  }
}

export default new WebSocketService()
```

---

### 7.6 使用示例

在 React 组件中使用：

```typescript
import { useEffect, useState } from 'react'
import { vehicleApi, Vehicle } from '../services/vehicles'
import websocketService from '../services/websocket'

const DashboardPage = () => {
  const [trucks, setTrucks] = useState<Vehicle[]>([])

  useEffect(() => {
    // 获取车辆列表
    loadVehicles()

    // 建立 WebSocket 连接
    const token = localStorage.getItem('token')
    if (token) {
      websocketService.connect(token)
      websocketService.subscribe(['vehicle.location', 'vehicle.telemetry'])

      // 监听位置更新
      websocketService.on('location_update', handleLocationUpdate)
      websocketService.on('telemetry_update', handleTelemetryUpdate)
    }

    return () => {
      // 清理
      websocketService.off('location_update', handleLocationUpdate)
      websocketService.off('telemetry_update', handleTelemetryUpdate)
      websocketService.disconnect()
    }
  }, [])

  const loadVehicles = async () => {
    try {
      const response = await vehicleApi.getList({ page: 1, pageSize: 20 })
      setTrucks(response.trucks)
    } catch (error) {
      console.error('加载车辆列表失败:', error)
    }
  }

  const handleLocationUpdate = (message: any) => {
    console.log('位置更新:', message)
    // 更新车辆位置
    setTrucks(prev => prev.map(truck => 
      truck.id === message.vehicleId
        ? { ...truck, location: message.data }
        : truck
    ))
  }

  const handleTelemetryUpdate = (message: any) => {
    console.log('遥测数据更新:', message)
    // 更新车辆遥测数据
    setTrucks(prev => prev.map(truck => 
      truck.id === message.vehicleId
        ? { ...truck, ...message.data }
        : truck
    ))
  }

  const handleStatusChange = async (vehicleId: string, newStatus: string) => {
    try {
      await vehicleApi.updateStatus(vehicleId, newStatus)
      // 刷新列表
      loadVehicles()
    } catch (error) {
      console.error('更新状态失败:', error)
    }
  }

  return (
    <div>
      {/* 渲染车辆列表 */}
      {trucks.map(truck => (
        <div key={truck.id}>
          {truck.licensePlate} - {truck.status}
        </div>
      ))}
    </div>
  )
}
```

---

### 7.7 环境变量配置

创建 `.env`:

```bash
# API Base URL
VITE_API_BASE_URL=http://localhost:8080/api/v1

# WebSocket URL
VITE_WS_URL=ws://localhost:8080/ws/realtime
```

创建 `.env.production`:

```bash
VITE_API_BASE_URL=https://api.cheya.com/api/v1
VITE_WS_URL=wss://api.cheya.com/ws/realtime
```

---

## 8. 后端实现建议 (Go + Gin)

### 8.1 项目结构

```
truck-monitor-backend/
├── main.go
├── config/
│   └── config.go
├── api/
│   ├── auth/
│   │   └── handler.go
│   ├── vehicle/
│   │   └── handler.go
│   └── monitoring/
│       └── handler.go
├── middleware/
│   ├── auth.go
│   └── cors.go
├── model/
│   ├── user.go
│   └── vehicle.go
├── service/
│   ├── auth.go
│   └── vehicle.go
├── repository/
│   └── vehicle_repo.go
├── websocket/
│   └── hub.go
└── utils/
    ├── jwt.go
    └── response.go
```

### 8.2 响应工具函数

创建 `utils/response.go`:

```go
package utils

import (
	"time"
	"github.com/gin-gonic/gin"
)

type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	Timestamp string      `json:"timestamp"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(200, Response{
		Code:      200,
		Message:   "success",
		Data:      data,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

func Error(c *gin.Context, code int, message string, err error) {
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}
	
	c.JSON(code, Response{
		Code:      code,
		Message:   message,
		Error:     errorMsg,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}
```

---

## 9. 测试建议

### 9.1 使用 Postman 测试

1. 导入 API 集合
2. 设置环境变量（BASE_URL, TOKEN）
3. 测试认证流程
4. 测试业务接口

### 9.2 使用 curl 测试

```bash
# 登录
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"zhangsan","password":"Password123!"}'

# 获取车辆列表
curl -X GET http://localhost:8080/api/v1/vehicles \
  -H "Authorization: Bearer <TOKEN>"

# 更新车辆状态
curl -X PUT http://localhost:8080/api/v1/vehicles/T-001/status \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"status":"Offline","reason":"维护"}'
```

---

## 10. 安全建议

1. **HTTPS**: 生产环境必须使用 HTTPS
2. **JWT 安全**: 
   - 使用强密钥
   - 设置合理的过期时间
   - 实现 token 刷新机制
3. **输入验证**: 严格验证所有输入参数
4. **SQL 注入防护**: 使用参数化查询
5. **CORS 配置**: 严格限制允许的源
6. **限流**: 实现 API 限流防止滥用
7. **日志记录**: 记录所有敏感操作

---

## 附录

### A. 完整错误码列表

详见第 6 节

### B. 数据字典

详见各接口的参数说明

### C. 更新日志

- **2025-11-11**: 初始版本发布

---

**文档维护**: CheYa 开发团队  
**最后更新**: 2025-11-11  
**版本**: v1.0.0



