import os
from pydantic_settings import BaseSettings

class Settings(BaseSettings):
    APP_NAME: str = "TTS SDK MVP Backend (Piper)"
    
    APP_DIR: str = os.path.dirname(os.path.dirname(__file__))
    
    BASE_DIR: str = os.path.dirname(APP_DIR)
    
    AUDIO_OUTPUT_DIR: str = os.path.join(BASE_DIR, "generated_audio")
    
    MODELS_DIR: str = os.path.join(APP_DIR, "models")
    
    #piper model paths (.onnx files and thier corresponding .onnx. json)
    MODEL_EN: str = os.path.join(MODELS_DIR, "en_US-lessac-medium.onnx")
    MODEL_HI: str = os.path.join(MODELS_DIR, "hi_IN-pratham-medium.onnx")
    #coqui tts model names

    #MODEL_EN: str = "tts_models/en/ljspeech/vits"
    #MODEL_HI: str = "tts_models/hi/fairseq/vits"

    class Config:
        env_file = ".env"

settings = Settings()

os.makedirs(settings.AUDIO_OUTPUT_DIR, exist_ok=True)
os.makedirs(settings.MODELS_DIR, exist_ok=True)






