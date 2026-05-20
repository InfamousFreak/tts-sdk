from fastapi import APIRouter, HTTPException, status
from fastapi.responses import FileResponse
from app.models.schema import TTSRequest, ErrorResponse
from app.services.tts_service import tts_service
import os

router = APIRouter(prefix="/api/v1/tts", tags=["Text_to_Speech"])

@router.post(
    "/synthesize",
    response_class=FileResponse,
    responses={
        200: {"content": {"audio/wav": {}}, "description": "Returns the generated WAV audio file."},
        400: {"model": ErrorResponse, "description": "Validation or language error."},
        500: {"model": ErrorResponse, "description": "Internal processing or inference failure."}
    }
)

async def synthesize_speech(payload: TTSRequest):

# step 4 and 6 validation and routing
    if payload.language not in ["en", "hi"]:
        raise HTTPException(
            status_code=status.HTTP_400_BAD_REQUEST,
            detail={"error": f"Unsupported language '{payload.language}', Supported: 'en', 'hi'"}
        
        )
    
    try:
        #run synchronous generation natively
        audio_file_path = tts_service.generate_speech(
            text=payload.text,
            lang=payload.language

        )

        return FileResponse(
            path=audio_file_path,
            media_type="audio/wav",
            filename=os.path.basename(audio_file_path)
        
        )
    
    except ValueError as val_err:
        raise HTTPException(
            status_code=status.HTTP_400_BAD_REQUEST,
            detail={"error": str(val_err)}
        )
    except FileNotFoundError as fnf_err:
            raise HTTPException(
                status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
                detail={"error":str(fnf_err)}
            )
    except Exception as exc:

        raise HTTPException(
            
            status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
            detail={"error": f"TTS Inference failed: {str(exc)}"}
        
        )
