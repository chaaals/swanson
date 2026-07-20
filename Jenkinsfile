pipeline {
    agent any

    stages {
        stage('Build') {
            agent {
                docker {
                    image 'golang:1.26'
                    reuseNode true
                }
            }
            steps {
                sh '''
                    ls -a
                    go version
                '''
            }
        }
    }
}