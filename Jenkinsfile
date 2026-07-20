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

                    echo [BUILD] Build Go API
                    go build -v -o ./swanson/app ./cmd/server

                    echo [TEST] Test Go API
                    go test

                    ls -a
                '''
            }
        }
    }
}