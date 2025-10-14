#!/bin/bash

# SSL Certificate Generator Script
# Usage: ./ssl-generator.sh [domain]

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Default values
DOMAIN="${1:-localhost}"
DAYS=365
KEY_SIZE=2048
CERT_DIR="./ssl-certs"
CA_DIR="./ca"

# Create directories
mkdir -p "$CERT_DIR"
mkdir -p "$CA_DIR"

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to generate self-signed certificate
generate_self_signed() {
    local domain=$1
    local key_file="$CERT_DIR/$domain.key"
    local cert_file="$CERT_DIR/$domain.crt"
    local csr_file="$CERT_DIR/$domain.csr"
    local config_file="$CERT_DIR/$domain.cnf"
    
    print_status "Generating self-signed certificate for: $domain"
    
    # Create OpenSSL config file
    cat > "$config_file" << EOF
[req]
default_bits = $KEY_SIZE
prompt = no
default_md = sha256
distinguished_name = dn
req_extensions = req_ext

[dn]
C = US
ST = State
L = City
O = Organization
OU = Organizational Unit
CN = $domain

[req_ext]
subjectAltName = @alt_names

[alt_names]
DNS.1 = $domain
DNS.2 = *.$domain
DNS.3 = localhost
IP.1 = 127.0.0.1
EOF

    # Generate private key
    print_status "Generating private key..."
    openssl genrsa -out "$key_file" $KEY_SIZE

    # Generate certificate signing request
    print_status "Generating Certificate Signing Request..."
    openssl req -new -key "$key_file" -out "$csr_file" -config "$config_file"

    # Generate self-signed certificate
    print_status "Generating self-signed certificate..."
    openssl x509 -req -in "$csr_file" -signkey "$key_file" -out "$cert_file" -days $DAYS -extensions req_ext -extfile "$config_file"

    # Clean up
    rm -f "$csr_file" "$config_file"
    
    print_status "Self-signed certificate generated:"
    echo "  Key file:  $key_file"
    echo "  Cert file: $cert_file"
}

# Function to generate CA and signed certificate
generate_ca_signed() {
    local domain=$1
    local ca_key="$CA_DIR/ca.key"
    local ca_cert="$CA_DIR/ca.crt"
    local key_file="$CERT_DIR/$domain.key"
    local cert_file="$CERT_DIR/$domain.crt"
    local csr_file="$CERT_DIR/$domain.csr"
    local config_file="$CERT_DIR/$domain.cnf"
    
    print_status "Generating CA-signed certificate for: $domain"
    
    # Generate CA if it doesn't exist
    if [ ! -f "$ca_key" ] || [ ! -f "$ca_cert" ]; then
        print_status "Generating Certificate Authority..."
        openssl genrsa -out "$ca_key" $KEY_SIZE
        openssl req -new -x509 -days $DAYS -key "$ca_key" -out "$ca_cert" -subj "/C=US/ST=State/L=City/O=My CA/CN=My Certificate Authority"
        print_status "CA generated: $ca_cert"
    fi
    
    # Create OpenSSL config file
    cat > "$config_file" << EOF
[req]
default_bits = $KEY_SIZE
prompt = no
default_md = sha256
distinguished_name = dn
req_extensions = req_ext

[dn]
C = US
ST = State
L = City
O = Organization
OU = Organizational Unit
CN = $domain

[req_ext]
subjectAltName = @alt_names
basicConstraints = CA:FALSE
keyUsage = digitalSignature, keyEncipherment
extendedKeyUsage = serverAuth

[alt_names]
DNS.1 = $domain
DNS.2 = *.$domain
DNS.3 = localhost
IP.1 = 127.0.0.1
EOF

    # Generate private key
    print_status "Generating private key..."
    openssl genrsa -out "$key_file" $KEY_SIZE

    # Generate certificate signing request
    print_status "Generating Certificate Signing Request..."
    openssl req -new -key "$key_file" -out "$csr_file" -config "$config_file"

    # Sign the certificate with CA
    print_status "Signing certificate with CA..."
    openssl x509 -req -in "$csr_file" -CA "$ca_cert" -CAkey "$ca_key" -CAcreateserial -out "$cert_file" -days $DAYS -extensions req_ext -extfile "$config_file"

    # Clean up
    rm -f "$csr_file" "$config_file" "$CA_DIR/ca.srl"
    
    print_status "CA-signed certificate generated:"
    echo "  Key file:  $key_file"
    echo "  Cert file: $cert_file"
    echo "  CA cert:   $ca_cert"
}

# Function to display certificate information
show_cert_info() {
    local cert_file=$1
    if [ -f "$cert_file" ]; then
        print_status "Certificate information:"
        openssl x509 -in "$cert_file" -text -noout | grep -E "Subject:|Issuer:|Not Before|Not After|DNS:"
    else
        print_error "Certificate file not found: $cert_file"
    fi
}

# Function to create PKCS12 bundle
create_pkcs12() {
    local domain=$1
    local key_file="$CERT_DIR/$domain.key"
    local cert_file="$CERT_DIR/$domain.crt"
    local p12_file="$CERT_DIR/$domain.p12"
    
    if [ -f "$key_file" ] && [ -f "$cert_file" ]; then
        print_status "Creating PKCS12 bundle..."
        openssl pkcs12 -export -out "$p12_file" -inkey "$key_file" -in "$cert_file" -passout pass:
        print_status "PKCS12 bundle created: $p12_file"
    else
        print_error "Key or certificate file not found"
    fi
}

# Simple menu function
show_menu() {
    echo -e "${BLUE}=== SSL Certificate Generator ===${NC}"
    echo "Domain: $DOMAIN"
    echo "Certificate directory: $CERT_DIR"
    echo
    echo "1) Self-signed certificate"
    echo "2) CA-signed certificate" 
    echo "3) Show certificate info"
    echo "4) Create PKCS12 bundle"
    echo "5) Quit"
    echo
    echo -n "Select option [1-5]: "
}

# Main function
main() {
    while true; do
        show_menu
        read choice
        
        case $choice in
            1)
                generate_self_signed "$DOMAIN"
                show_cert_info "$CERT_DIR/$DOMAIN.crt"
                ;;
            2)
                generate_ca_signed "$DOMAIN"
                show_cert_info "$CERT_DIR/$DOMAIN.crt"
                ;;
            3)
                show_cert_info "$CERT_DIR/$DOMAIN.crt"
                ;;
            4)
                create_pkcs12 "$DOMAIN"
                ;;
            5)
                print_status "Goodbye!"
                exit 0
                ;;
            *)
                print_error "Invalid option. Please try again."
                ;;
        esac
        
        echo
        echo "Press Enter to continue..."
        read
    done
}

# Check if OpenSSL is installed
if ! command -v openssl &> /dev/null; then
    print_error "OpenSSL is not installed. Please install it first."
    exit 1
fi

# Run main function
main