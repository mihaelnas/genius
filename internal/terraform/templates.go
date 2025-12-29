package terraform

// Variables communes à tous les providers
const VariablesTemplate = `
variable "project_name" {
  description = "Nom du projet Genius"
  type        = string
}

variable "project_id" {
  description = "ID du projet Cloud (GCP)"
  type        = string
  default     = ""
}

variable "region" {
  description = "Région de déploiement"
  type        = string
  default = "us-central1"
}

variable "node_count" {
  description = "Nombre de noeuds dans le cluster"
  type        = number
  default     = 1
}
`

// Template pour Google Cloud (GKE Standard pour permettre le scaling manuel)
// Note: Autopilot ne permet pas de gérer 'node_count' manuellement.
const GcpTemplate = `
terraform {
  required_providers {
    google = {
      source = "hashicorp/google"
      version = "4.51.0"
    }
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}

# --- GKE AUTOPILOT ---
resource "google_container_cluster" "primary" {
  name     = "${var.project_name}-cluster"
  location = var.region

  networking_mode = "VPC_NATIVE"

  ip_allocation_policy {}
  
  # La magie est ici :
  enable_autopilot = true
}

# --- REGISTRY ---
# On utilise un bloc "lifecycle" pour éviter l'erreur "already exists" si on relance
resource "google_artifact_registry_repository" "repo" {
  location      = var.region
  repository_id = "${var.project_name}-repo"
  format        = "DOCKER"
  
  lifecycle {
    ignore_changes = all
  }
}

output "cluster_name" {
  value = google_container_cluster.primary.name
}
`

// Template pour AWS (EKS)
const AwsTemplate = `
terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = var.region
}

# VPC (Réseau)
module "vpc" {
  source = "terraform-aws-modules/vpc/aws"
  name   = "${var.project_name}-vpc"
  cidr   = "10.0.0.0/16"

  azs             = ["${var.region}a", "${var.region}b"]
  private_subnets = ["10.0.1.0/24", "10.0.2.0/24"]
  public_subnets  = ["10.0.101.0/24", "10.0.102.0/24"]

  enable_nat_gateway = true
}

# EKS Cluster
module "eks" {
  source  = "terraform-aws-modules/eks/aws"
  version = "~> 19.0"

  cluster_name    = "${var.project_name}-cluster"
  cluster_version = "1.27"
  
  cluster_endpoint_public_access = true

  vpc_id     = module.vpc.vpc_id
  subnet_ids = module.vpc.private_subnets

  eks_managed_node_group_defaults = {
    instance_types = ["t3.medium"]
  }

  eks_managed_node_groups = {
    default = {
      min_size     = 1
      max_size     = 10
      desired_size = var.node_count # Scaling dynamique
    }
  }
}
`