import redis
import json
import time
import psycopg2
import os

# 1. Konfigurasi Koneksi
REDIS_URL = os.getenv("REDIS_URL", "localhost:6379")
# DB_URL sudah mendukung sslmode=disable dari docker-compose
DB_URL = os.getenv("DB_URL", "dbname=task_db user=user password=password host=db")

# Inisialisasi Redis
r = redis.from_url(f"redis://{REDIS_URL}")

def update_task_status(task_id, status, result=None):
    try:
        conn = psycopg2.connect(DB_URL)
        cur = conn.cursor()
        cur.execute(
            "UPDATE tasks SET status = %s, result = %s WHERE id = %s",
            (status, result, task_id)
        )
        conn.commit()
        cur.close()
        conn.close()
    except Exception as e:
        print(f"Error updating database: {e}")

def handle_presence_notification(payload_str):
    # payload_str di sini adalah string JSON dari Go
    payload = json.loads(payload_str)
    user_id = payload.get('user_id')
    presence_id = payload.get('presence_id')
    
    print(f">>> Processing for {user_id} with ID {presence_id}")
    time.sleep(2)
    return f"Notification sent for user {user_id} (Presence: {presence_id})"

def process_task():
    print("--- Presence Worker is Active ---")
    print(f"Connected to Redis at {REDIS_URL}")
    
    while True:
        # BRPOP memblokir hingga ada tugas masuk
        task_data = r.brpop("task_queue")
        
        if task_data:
            # task_data[1] adalah payload JSON dari Go
            task = json.loads(task_data[1])
            task_id = task['id']
            task_type = task['type']
            
            print(f"[*] Menangani Task {task_id} | Type: {task_type}")
            update_task_status(task_id, "PROCESSING")

            try:
                if task_type == "PRESENCE_NOTIFICATION":
                    # Panggil logika khusus presensi
                    result = handle_presence_notification(task['payload'])
                else:
                    # Logika default untuk tugas testing
                    time.sleep(5)
                    result = f"Task {task_id} processed by generic handler."
                
                # Update Status Akhir ke SUCCESS
                update_task_status(task_id, "SUCCESS", result)
                print(f"[v] Task {task_id} Selesai.")
                
            except Exception as e:
                print(f"[!] Gagal memproses task {task_id}: {e}")
                update_task_status(task_id, "FAILED", str(e))

if __name__ == "__main__":
    # Beri waktu sedikit agar DB ready (opsional tapi bagus untuk stabilitas)
    time.sleep(5)
    process_task()