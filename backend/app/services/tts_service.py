import os
import uuid
import wave 
#from TTS.api import TTS
from piper import PiperVoice
from app.config import settings

class TTSService:
    def __init__(self):
        self.models = {}
        self.supported_languages = {
            "en": settings.MODEL_EN,
            "hi": settings.MODEL_HI
        }
        
    
    def _get_model(self, lang: str) -> PiperVoice:
        if lang not in self.models:
            if lang not in self.supported_languages:
                raise ValueError(f"Unsupported language: {lang}")
            
            model_path = self.supported_languages[lang]
            
            #sanity check to ensure the developer actually downloaded the model files
            if not os.path.exists(model_path):
                raise FileNotFoundError(f"Model file not found at {model_path}. Please download the .onnx and .onnx.json files.")
            
            #load int oonnx runtime
            self.models[lang] = PiperVoice.load(model_path)
            
        return self.models[lang]
    
    def generate_speech(self, text: str, lang: str) -> str:
        try:

            voice = self._get_model(lang)
            filename = f"{lang}_{uuid.uuid4().hex}.wav"
            file_path = os.path.join(settings.AUDIO_OUTPUT_DIR, filename)
            
            #synthesize directly into wav filestream
            with wave.open(file_path, "wb") as wav_file:
                voice.synthesize_wav(text, wav_file)#tts_model.tts_to_file(text=text, file_path=file_path)

            if not os.path.exists(file_path):
                raise RuntimeError("Audio generation failed to produce a file.")
            
            return file_path
        except Exception as e:
            raise RuntimeError(f"Inference error: {str(e)}")

#singleton instance
tts_service = TTSService()