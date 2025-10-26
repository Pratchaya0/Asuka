use actix_web::{web, App, HttpResponse, HttpServer, Result};
use serde::{Deserialize, Serialize};
use std::env;

#[derive(Serialize, Deserialize, Clone)]
struct Video {
    id: i32,
    title: String,
    description: String,
    duration: i32,
    status: String,
    created_at: String,
}

#[derive(Serialize, Deserialize)]
struct CreateVideoRequest {
    title: String,
    description: String,
}

async fn get_videos() -> Result<HttpResponse> {
    // TODO: Implement database query with Diesel
    // For now, return mock data
    let videos = vec![
        Video {
            id: 1,
            title: "Sample Video 1".to_string(),
            description: "This is a sample video".to_string(),
            duration: 120,
            status: "ready".to_string(),
            created_at: "2024-01-01T00:00:00Z".to_string(),
        },
        Video {
            id: 2,
            title: "Sample Video 2".to_string(),
            description: "This is another sample video".to_string(),
            duration: 180,
            status: "ready".to_string(),
            created_at: "2024-01-02T00:00:00Z".to_string(),
        },
    ];

    Ok(HttpResponse::Ok().json(videos))
}

async fn get_video(path: web::Path<i32>) -> Result<HttpResponse> {
    let video_id = path.into_inner();
    
    // TODO: Implement database query with Diesel
    let video = Video {
        id: video_id,
        title: format!("Video {}", video_id),
        description: "Sample description".to_string(),
        duration: 120,
        status: "ready".to_string(),
        created_at: chrono::Utc::now().to_rfc3339(),
    };

    Ok(HttpResponse::Ok().json(video))
}

async fn create_video(req: web::Json<CreateVideoRequest>) -> Result<HttpResponse> {
    // TODO: Implement database insert with Diesel
    
    let video = Video {
        id: 999,
        title: req.title.clone(),
        description: req.description.clone(),
        duration: 0,
        status: "processing".to_string(),
        created_at: chrono::Utc::now().to_rfc3339(),
    };

    Ok(HttpResponse::Created().json(video))
}

async fn update_video(
    path: web::Path<i32>,
    req: web::Json<CreateVideoRequest>
) -> Result<HttpResponse> {
    let video_id = path.into_inner();
    
    // TODO: Implement database update with Diesel
    let video = Video {
        id: video_id,
        title: req.title.clone(),
        description: req.description.clone(),
        duration: 120,
        status: "ready".to_string(),
        created_at: chrono::Utc::now().to_rfc3339(),
    };

    Ok(HttpResponse::Ok().json(video))
}

async fn delete_video(path: web::Path<i32>) -> Result<HttpResponse> {
    let _video_id = path.into_inner();
    
    // TODO: Implement database delete with Diesel
    Ok(HttpResponse::NoContent().finish())
}

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    env_logger::init_from_env(env_logger::Env::new().default_filter_or("info"));

    let port = env::var("PORT")
        .unwrap_or_else(|_| "8082".to_string())
        .parse::<u16>()
        .expect("PORT must be a number");

    HttpServer::new(|| {
        App::new()
            .route("/health", web::get().to(|| async {
                HttpResponse::Ok().json(serde_json::json!({
                    "status": "ok",
                    "service": "video-service"
                }))
            }))
            .service(
                web::scope("/api/v1")
                    .service(
                        web::scope("/videos")
                            .route("", web::get().to(get_videos))
                            .route("", web::post().to(create_video))
                            .route("/{id}", web::get().to(get_video))
                            .route("/{id}", web::put().to(update_video))
                            .route("/{id}", web::delete().to(delete_video))
                    )
            )
    })
    .bind(("0.0.0.0", port))?
    .run()
    .await
}
