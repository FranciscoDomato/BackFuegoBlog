#!/usr/bin/env python3
import sys
import os
import requests
import frontmatter
from datetime import datetime
import dotenv

# Carga el .env de la raíz del proyecto
dotenv.load_dotenv()

API_URL = os.getenv("BLOG_BASE_URL", "http://localhost:8080")
API_KEY = os.getenv("BLOG_ADMIN_API_KEY")

def main():
    if len(sys.argv) < 2:
        print("Uso: python scripts/publish.py <archivo.md>")
        sys.exit(1)

    filepath = sys.argv[1]
    if not os.path.exists(filepath):
        script_dir = os.path.dirname(os.path.abspath(__file__))
        project_dir = os.path.dirname(script_dir)
        alternative_path = os.path.join(project_dir, filepath)
        
        if os.path.exists(alternative_path):
            filepath = alternative_path
        else:
            print(f"❌ Error: El archivo '{sys.argv[1]}' no existe.")
            sys.exit(1)

    # 1. Leer el archivo Markdown
    print(f"📖 Leyendo {filepath}...")
    with open(filepath, 'r', encoding='utf-8') as f:
        post = frontmatter.load(f)

    metadata = post.metadata
    body = post.content

    # Validaciones básicas
    required_fields = ['title', 'slug']
    for field in required_fields:
        if field not in metadata:
            print(f"❌ Error: El archivo .md debe tener el campo '{field}' en el frontmatter.")
            sys.exit(1)

    # Preparar el payload para la API
    payload = {
        "title": metadata.get("title"),
        "slug": metadata.get("slug"),
        "date": metadata.get("date", datetime.now().isoformat() + "Z"),
        "author": metadata.get("author", "Anónimo"),
        "excerpt": metadata.get("excerpt", ""),
        "status": metadata.get("status", "draft"),
        "body": body
    }

    headers = {
        "Content-Type": "application/json",
        "X-API-Key": API_KEY
    }

    # 2. Buscar si el post ya existe
    print(f"🔍 Buscando si el slug '{payload['slug']}' ya existe...")
    try:
        resp = requests.get(f"{API_URL}/admin/posts", headers=headers)
        
        if resp.status_code == 200:
            posts = resp.json()
            existing_post = next((p for p in posts if p["slug"] == payload["slug"]), None)
        else:
            existing_post = None
            print(f"⚠️ No se pudo consultar la lista de posts (Status: {resp.status_code}). Se intentará crear.")
            
    except requests.exceptions.ConnectionError:
        print(f"❌ Error: No se pudo conectar al backend en {API_URL}. ¿Está corriendo el servidor?")
        sys.exit(1)

    # 3. Crear o Actualizar
    if existing_post:
        post_id = existing_post["id"]
        print(f"🔄 El post ya existe (ID: {post_id}). Actualizando...")
        url = f"{API_URL}/admin/posts/{post_id}"
        method = requests.put
    else:
        print("✨ El post es nuevo. Creando...")
        url = f"{API_URL}/admin/posts"
        method = requests.post

    # 4. Enviar la petición
    try:
        response = method(url, json=payload, headers=headers)
        
        if response.status_code in [200, 201]:
            print(f"✅ ¡Éxito! Post guardado correctamente.")
            print(f"   Estado: {payload['status']}")
            print(f"   URL: {API_URL}/posts/{payload['slug']}")
        else:
            print(f"❌ Error de la API ({response.status_code}): {response.text}")
            
    except Exception as e:
        print(f"❌ Error de red al intentar guardar: {e}")

if __name__ == "__main__":
    main()