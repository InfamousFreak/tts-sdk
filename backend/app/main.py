from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse
from fastapi.middleware.cors import CORSMiddleware
from app.config import settings
from app.routes import tts_routes

app = FastAPI(

    title=settings.APP_NAME,
    version="1.0.0",
    description="MVP Backend providing high-speed local inference for English and Hindi speech synthesis."

)

app.add_middleware(

    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],

)


@app.exception_handler(Exception)
async def global_exception_handler(request: Request, exc: Exception):
    return JSONResponse(

        status_code=500,
        content={"error": f"Internal Server Error: {str(exc)}"}

    )

app.include_router(tts_routes.router)

@app.get("/health", tags=["Health"])

async def health_check():
    return {"status": "healthy", "app": settings.APP_NAME}

if __name__ == "__main__":

    import uvicorn
    uvicorn.run("main:app", host="0.0.0.0", port=8000, reload=True)