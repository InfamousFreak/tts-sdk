import requests

BASE_URL = "http://localhost:8000/api/v1/tts/synthesize"

def test_tts(text, lang, output_filename):
    payload = {"text": text, "language": lang}
    print(f"Sending payload to [{lang}] => '{text}'")
    
    response = requests.post(BASE_URL, json=payload)
    
    if response.status_code == 200:
        with open(output_filename, "wb")as f:
            f.write(response.content)
            
        print(f"Success! Audio saved to {output_filename}\n")
        
    else:
        print(f"Failed with status code {response.status_code}")
        print(f"Response: {response.json()}\n")
        
        
if __name__ == "__main__":
    
    test_tts("System verification successful. Audio pipeline is operational.", "en", "verify_en.wav")
    
    test_tts("प्रणाली का सत्यापन सफल रहा।", "hi", "verify_hi.wav")
    
    test_tts("Testing error tracking.", "fr", "verify_fr.wav")