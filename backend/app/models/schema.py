from pydantic import BaseModel, Field

class TTSRequest(BaseModel):

    text: str = Field(...,min_length=1, description="Text to synthesize into speech")
    language: str = Field(..., description="Language code: 'en' for English, 'hi' for Hindi")

    class Config:
        json_schema_extra = {
            "example": {
                "text": "Hello world, welcome to speech sdk.",
                "language": "en"
            }
        }

class ErrorResponse(BaseModel):
    error:str
