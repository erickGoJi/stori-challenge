# ------------------------------------------------------------
# 🧰 CONFIGURACIÓN GENERAL
# ------------------------------------------------------------

SERVICE_NAME := stori-challenge
FUNCTION_NAME := processCSV
BUILD_DIR := bin
ZIP_FILE := $(FUNCTION_NAME).zip
REGION := us-east-1
ARCH := arm64
STAGE ?= dev
AWS_PROFILE ?= challenge
S3_BUCKET ?= stori-challenge-bucket-$(STAGE)

# ------------------------------------------------------------
# ⚙️ COMANDOS PRINCIPALES
# ------------------------------------------------------------

.PHONY: all build zip deploy clean run logs logs-live upload buckets list

# Compila el binario para Lambda (Go 1.x)
build:
	@echo "🚧 Compilando Lambda para Linux ARM64..."
	GOOS=linux GOARCH=$(ARCH) go build -o bootstrap ./cmd/lambda
	@echo "✅ Compilación terminada."

# Empaqueta el binario en un zip listo para Serverless
zip: build
	@echo "📦 Creando ZIP..."
	zip -q $(ZIP_FILE) bootstrap
	rm bootstrap
	@echo "✅ Archivo empaquetado: $(ZIP_FILE)"

# Despliega con Serverless Framework
deploy: zip
	@echo "🚀 Desplegando $(SERVICE_NAME) en stage=$(STAGE) usando perfil $(AWS_PROFILE)..."
	serverless deploy --stage $(STAGE) --aws-profile $(AWS_PROFILE)
	@echo "✅ Despliegue completado."

# Limpia los artefactos de compilación
clean:
	@echo "🧹 Limpiando archivos..."
	rm -f $(ZIP_FILE) bootstrap
	@echo "✅ Limpieza completada."

# Ejecuta la función localmente con Serverless
run:
	@echo "🧪 Ejecutando Lambda local..."
	serverless invoke local --function $(FUNCTION_NAME) --aws-profile $(AWS_PROFILE)

# Ver logs desde AWS CloudWatch
logs:
	@echo "🪵 Mostrando logs recientes..."
	serverless logs --function $(FUNCTION_NAME) --stage $(STAGE) --region $(REGION) --aws-profile $(AWS_PROFILE)

# Ver logs en tiempo real (tail)
logs-live:
	@echo "📡 Mostrando logs en tiempo real..."
	serverless logs --function $(FUNCTION_NAME) --stage $(STAGE) --region $(REGION) --aws-profile $(AWS_PROFILE) --tail

# ------------------------------------------------------------
# ☁️ AWS INTERACCIÓN
# ------------------------------------------------------------

# Subir un archivo CSV de prueba al bucket configurado
upload:
ifndef S3_BUCKET
	$(error ❌ Variable S3_BUCKET no definida. Usa 'export S3_BUCKET=tu-bucket' o edita el Makefile)
endif
	@echo "☁️ Subiendo archivo de prueba a s3://$(S3_BUCKET)/transactions.csv ..."
	aws s3 cp ./transactions.csv s3://$(S3_BUCKET)/transactions.csv --profile $(AWS_PROFILE)
	@echo "✅ Archivo subido. La Lambda se ejecutará automáticamente."

# Mostrar todos los buckets disponibles
buckets:
	aws s3 ls --profile $(AWS_PROFILE)

# Ver el contenido del bucket configurado
list:
ifndef S3_BUCKET
	$(error ❌ Variable S3_BUCKET no definida. Usa 'export S3_BUCKET=tu-bucket' o edita el Makefile)
endif
	aws s3 ls s3://$(S3_BUCKET)/ --profile $(AWS_PROFILE)

# Crea el bucket S3 si no existe
create-bucket:
	@echo "🪣 Verificando bucket $(S3_BUCKET)..."
	@if aws s3api head-bucket --bucket $(S3_BUCKET) --profile $(AWS_PROFILE) 2>/dev/null; then \
		echo "✅ El bucket $(S3_BUCKET) ya existe."; \
	else \
		echo "🆕 Creando bucket $(s3_BUCKET)..."; \
		aws s3api create-bucket --bucket $(S3_BUCKET) --region $(REGION) --profile $(AWS_PROFILE) --create-bucket-configuration LocationConstraint=$(REGION) || true; \
		echo "✅ Bucket creado exitosamente."; \
	fi
