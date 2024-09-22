@Library ('jenkins-global-lib')_
pipeline {
    agent { label 'cs-pb-v3-stage-codebuilder-agent' } 
    stages {

        stage('prepare') {
            steps{
                script {
                    prepare()      
                }    
            }
        }             

        stage('environment-validation') {
            steps{
                script {
                    environmentValidation()      
                }    
            }
        }

        stage('build') {
            steps{
                script {
                    build(type:'go')
                }
            }
        }

        stage('docker-build') {
            steps{  
                script {
                      dockerBuild()
                }
            }
        }

        stage('deploy') {
            steps{  
                script {
                      deploy()
                }    
            }
        }
    }
    post { 
        always { 
            sendNotification()
        }
    }
}
