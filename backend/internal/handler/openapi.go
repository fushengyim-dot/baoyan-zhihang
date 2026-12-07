package handler

import (
	"net/http"
)

// OpenAPIDocument is the single published contract used by Swagger and by the
// apitest suite. It is served without authentication so reviewers can read it.
const OpenAPIDocument = `{
  "openapi": "3.0.3",
  "info": {
    "title": "Campus Claw 课程作业 API",
    "version": "0.0.2",
    "description": "第1–10课交付接口；除健康检查与文档外都需要 Bearer 或同站会话 Cookie。"
  },
  "servers": [
    {
      "url": "/"
    }
  ],
  "components": {
    "securitySchemes": {
      "bearerAuth": {
        "type": "http",
        "scheme": "bearer"
      }
    },
    "schemas": {
      "Error": {
        "type": "object",
        "properties": {
          "code": {
            "type": "string"
          },
          "data": {
            "nullable": true
          },
          "message": {
            "type": "string"
          }
        }
      },
      "Session": {
        "type": "object",
        "properties": {
          "id": {
            "type": "string"
          },
          "title": {
            "type": "string"
          }
        }
      },
      "Citation": {
        "type": "object",
        "properties": {
          "ordinal": {
            "type": "integer"
          },
          "chunk_id": {
            "type": "string"
          },
          "document_id": {
            "type": "string"
          },
          "title": {
            "type": "string"
          },
          "heading_path": {
            "type": "string"
          },
          "excerpt": {
            "type": "string"
          },
          "score": {
            "type": "number"
          }
        }
      },
      "ChatEvent": {
        "type": "object",
        "description": "SSE data 帧：meta 先于正文，随后 delta，最后 done 或 error。",
        "properties": {
          "type": {
            "type": "string",
            "enum": [
              "meta",
              "delta",
              "done",
              "error"
            ]
          },
          "meta": {
            "type": "object"
          },
          "delta": {
            "type": "string"
          },
          "done": {
            "type": "object"
          },
          "error": {
            "type": "string"
          }
        }
      }
    }
  },
  "paths": {
    "/health": {
      "get": {
        "summary": "健康检查（免认证）",
        "security": [],
        "responses": {
          "200": {
            "description": "依赖连通状态"
          },
          "503": {
            "description": "依赖不可用"
          }
        }
      }
    },
    "/api/v1/sessions": {
      "post": {
        "summary": "登录并获取会话令牌",
        "security": [],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": [
                  "username",
                  "password"
                ],
                "properties": {
                  "username": {
                    "type": "string"
                  },
                  "password": {
                    "type": "string"
                  }
                }
              }
            }
          }
        },
        "responses": {
          "200": {
            "description": "登录成功"
          },
          "401": {
            "description": "账号或密码错误"
          },
          "503": {
            "description": "依赖不可用"
          }
        }
      }
    },
    "/api/v1/knowledge/search": {
      "post": {
        "summary": "三模式资料检索",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": [
                  "query"
                ],
                "properties": {
                  "query": {
                    "type": "string",
                    "maxLength": 200
                  },
                  "mode": {
                    "type": "string",
                    "enum": [
                      "keyword",
                      "vector",
                      "hybrid"
                    ]
                  },
                  "top_k": {
                    "type": "integer",
                    "minimum": 1,
                    "maximum": 20
                  }
                }
              }
            }
          }
        },
        "responses": {
          "200": {
            "description": "按编号排列的引用"
          },
          "400": {
            "description": "参数非法"
          },
          "401": {
            "description": "未登录"
          },
          "403": {
            "description": "VECTOR_DISABLED"
          },
          "503": {
            "description": "DEPENDENCY_UNAVAILABLE"
          }
        }
      }
    },
    "/api/v1/knowledge/chunks/{chunk_id}": {
      "get": {
        "summary": "读取引用片段原文",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "chunk_id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "片段正文"
          },
          "404": {
            "description": "不存在或不在当前范围"
          }
        }
      }
    },
    "/api/v1/teacher/assistant/prompt": {
      "get": {
        "summary": "读取当前提示词版本",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "responses": {
          "200": {
            "description": "提示词或 null"
          },
          "403": {
            "description": "非教师"
          }
        }
      },
      "put": {
        "summary": "教师设置提示词并生成新版本",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": [
                  "body"
                ],
                "properties": {
                  "body": {
                    "type": "string",
                    "maxLength": 4000
                  }
                }
              }
            }
          }
        },
        "responses": {
          "200": {
            "description": "新版本"
          },
          "400": {
            "description": "参数非法"
          },
          "403": {
            "description": "非教师"
          }
        }
      }
    },
    "/api/v1/teacher/assistant/skills": {
      "get": {
        "summary": "列出教师自己的技能",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "responses": {
          "200": {
            "description": "技能列表"
          },
          "403": {
            "description": "非教师"
          }
        }
      },
      "post": {
        "summary": "保存技能（tools 支持 工具名@服务器名）",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": [
                  "name",
                  "body"
                ],
                "properties": {
                  "name": {
                    "type": "string"
                  },
                  "category": {
                    "type": "string",
                    "enum": [
                      "guidance",
                      "grading",
                      "explanation"
                    ]
                  },
                  "description": {
                    "type": "string"
                  },
                  "body": {
                    "type": "string"
                  },
                  "tools": {
                    "type": "array",
                    "items": {
                      "type": "string"
                    }
                  }
                }
              }
            }
          }
        },
        "responses": {
          "201": {
            "description": "已保存"
          },
          "400": {
            "description": "格式/工具引用非法或服务器未连接"
          },
          "403": {
            "description": "非教师"
          }
        }
      }
    },
    "/api/v1/chat/sessions": {
      "get": {
        "summary": "列出本人会话",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "responses": {
          "200": {
            "description": "会话列表"
          },
          "403": {
            "description": "非学生"
          }
        }
      },
      "post": {
        "summary": "新建会话",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "title": {
                    "type": "string",
                    "maxLength": 120
                  }
                }
              }
            }
          }
        },
        "responses": {
          "201": {
            "description": "会话"
          },
          "400": {
            "description": "参数非法"
          }
        }
      }
    },
    "/api/v1/chat/sessions/{session_id}": {
      "get": {
        "summary": "读取本人会话",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "session_id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "会话"
          },
          "404": {
            "description": "不存在或不属于当前账号"
          }
        }
      }
    },
    "/api/v1/chat/sessions/{session_id}/messages": {
      "get": {
        "summary": "读取会话消息（含引用）",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "session_id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "消息列表"
          },
          "404": {
            "description": "会话不存在"
          }
        }
      },
      "post": {
        "summary": "发送一条消息并以 SSE 流式接收回答",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "session_id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": [
                  "question"
                ],
                "properties": {
                  "question": {
                    "type": "string",
                    "maxLength": 400
                  }
                }
              }
            }
          }
        },
        "responses": {
          "200": {
            "description": "text/event-stream",
            "content": {
              "text/event-stream": {
                "schema": {
                  "$ref": "#/components/schemas/ChatEvent"
                }
              }
            }
          },
          "400": {
            "description": "参数非法"
          },
          "404": {
            "description": "会话不存在"
          }
        }
      }
    },
    "/api/v1/teacher/mcp/servers": {
      "get": {
        "summary": "列出本人登记的工具服务（不含令牌）",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "responses": {
          "200": {
            "description": "列表，含 has_token 标记"
          },
          "403": {
            "description": "非教师"
          }
        }
      },
      "post": {
        "summary": "登记工具服务（名称 + Base URL）",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": [
                  "name",
                  "base_url"
                ],
                "properties": {
                  "name": {
                    "type": "string"
                  },
                  "base_url": {
                    "type": "string"
                  }
                }
              }
            }
          }
        },
        "responses": {
          "201": {
            "description": "已登记"
          },
          "400": {
            "description": "名称或地址非法"
          }
        }
      }
    },
    "/api/v1/teacher/mcp/servers/{server_id}/connect": {
      "post": {
        "summary": "连接：握手 + 工具发现",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "server_id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "已连接并替换工具清单"
          },
          "404": {
            "description": "服务器不存在"
          },
          "502": {
            "description": "握手或发现失败"
          }
        }
      }
    },
    "/api/v1/teacher/mcp/servers/{server_id}/disconnect": {
      "post": {
        "summary": "断开：清空清单并禁止调用",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "server_id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "已断开"
          },
          "404": {
            "description": "服务器不存在"
          }
        }
      }
    },
    "/api/v1/teacher/mcp/servers/{server_id}": {
      "delete": {
        "summary": "删除工具服务",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "server_id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "已删除"
          }
        }
      }
    },
    "/api/v1/teacher/mcp/calls": {
      "get": {
        "summary": "查看本人范围内的工具调用记录（默认 50 条上限）",
        "security": [
          {
            "bearerAuth": []
          }
        ],
        "responses": {
          "200": {
            "description": "tool/server/status/actor/session/turn/time"
          },
          "403": {
            "description": "非教师"
          }
        }
      }
    },
    "/openapi.json": {
      "get": {
        "summary": "本文件",
        "security": [],
        "responses": {
          "200": {
            "description": "OpenAPI 文档"
          }
        }
      }
    },
    "/docs": {
      "get": {
        "summary": "Swagger 页面",
        "security": [],
        "responses": {
          "200": {
            "description": "HTML"
          }
        }
      }
    }
  }
}`

const docsHTML = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><title>API 文档 · Campus Claw</title>
<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui.css">
<style>body{margin:0;font-family:system-ui,sans-serif}#fallback{padding:1rem}#fallback a{color:#2f5bd7}</style>
</head><body>
<div id="fallback"><p>正在加载 Swagger UI。若网络不可用，可直接下载契约：<a href="/openapi.json">/openapi.json</a>。</p></div>
<div id="swagger"></div>
<script src="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>
<script>
window.addEventListener('load',function(){
 var el=document.getElementById('swagger');
 if(!window.SwaggerUIBundle){document.getElementById('fallback').innerHTML='<p>Swagger UI 未能加载（离线环境）。接口契约仍可在 <a href="/openapi.json">/openapi.json</a> 查看，并可用 curl 试调。</p>';return;}
 document.getElementById('fallback').remove();
 window.SwaggerUIBundle({url:'/openapi.json',dom_id:'#swagger',deepLinking:true,
  requestInterceptor:function(req){
   try{var token=localStorage.getItem('bearer_token');if(token&&!req.headers.Authorization){req.headers.Authorization='Bearer '+token;}}catch(e){}
   return req;
  },
  onComplete:function(){
   var token=localStorage.getItem('bearer_token')||'';
   if(!token){var input=window.prompt('粘贴登录返回的 Bearer 令牌（仅存本机浏览器）：','');if(input){token=input.trim();localStorage.setItem('bearer_token',token);}}
   var box=document.createElement('p');box.style.padding='0 1rem';box.textContent='已载入令牌时，Swagger 的 Try it out 会带上 Authorization。';
   document.body.insertBefore(box,document.getElementById('swagger'));
  }});
});
</script></body></html>`

// WithOpenAPI serves the contract and a browser Swagger page.
func WithOpenAPI(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/openapi.json":
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", "GET")
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, _ = w.Write([]byte(OpenAPIDocument))
		case "/docs":
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", "GET")
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(docsHTML))
		default:
			next.ServeHTTP(w, r)
		}
	})
}
